// Package crawl handles visiting every page on the seed's host and reporting each page's links
//
//go:generate mockgen -source=crawl.go -destination=mock_fetcher_test.go -package=crawl
package crawl

import (
	"context"
	"errors"
	"net/url"

	"github.com/sarah-farag/crawler/internal/fetch"
	"github.com/sarah-farag/crawler/internal/urlnorm"
)

// Page is the result of fetching one url
type Page = fetch.Page

// Report is the result of crawling a page
type Report struct {
	// URL is the link of the page that was visited
	URL string
	// Links are the resolved full URLs found on the page
	Links []string
	// Err is when a page couldn't be returned
	Err error
}

// Fetcher downloads a page
type Fetcher interface {
	Fetch(ctx context.Context, u *url.URL) (Page, error)
}

// crawler holds the state of one crawl.
// Only the coordinator goroutine (run) touches it, so it needs no locks.
type crawler struct {
	// seedHost is the only host whose links are followed
	seedHost string
	// visited holds the normalised URL of every page ever queued
	visited map[string]bool
	// queue holds the pages waiting to be fetched
	queue *queue
	// report is called once for each finished page
	report func(Report)
	// maxPages is the most pages to visit; 0 means no limit
	maxPages int
}

// result is what a worker sends back after fetching one page
type result struct {
	u    *url.URL
	page Page
	err  error
}

// Crawl visits every page on seed's host, starting from seed, and calls report
// once for each page visited. Links to other hosts are reported but not followed.
func Crawl(ctx context.Context, seed *url.URL, f Fetcher, workers int, maxPages int, report func(Report)) error {
	if seed == nil {
		return errors.New("crawl: seed URL is required")
	}
	c := newCrawler(seed, maxPages, report)
	jobs, results := startWorkers(ctx, f, workers)
	// closing jobs tells the workers there is no more work, so they exit
	defer close(jobs)

	return c.run(ctx, jobs, results)

}

// newCrawler returns a crawler for one crawl, with seed already queued
func newCrawler(seed *url.URL, maxPages int, report func(Report)) *crawler {
	c := &crawler{
		seedHost: seed.Hostname(),
		visited:  map[string]bool{},
		queue:    &queue{},
		report:   report,
		maxPages: maxPages,
	}
	c.enqueue(seed)
	return c
}

// startWorkers starts n workers and returns the channels used to talk to them:
// jobs to hand out URLs, results to collect fetched pages.
func startWorkers(ctx context.Context, f Fetcher, n int) (chan<- *url.URL, <-chan result) {
	jobs := make(chan *url.URL)
	results := make(chan result)
	for i := 0; i < n; i++ {
		go worker(ctx, f, jobs, results)
	}
	return jobs, results
}

// run is the coordinator loop, Each round it either hands the next URL to a free
// worker or handles one finished page, until no work is left or the crawl is cancelled
func (c *crawler) run(ctx context.Context, jobs chan<- *url.URL, results <-chan result) error {
	// next is the URL taken from the queue, waiting for a free worker
	var next *url.URL
	// inFlight counts jobs handed to workers whose results are not back yet
	inFlight := 0

	for {
		cancelled := ctx.Err() != nil

		// take the next URL from the queue, unless one is already waiting or we were cancelled
		if next == nil && !cancelled {
			next, _ = c.queue.pop()
		}

		// the crawl is over when no worker is busy and there is nothing left to hand out
		// (after cancellation, waiting work is dropped, so only busy workers matter)
		if inFlight == 0 && (next == nil || cancelled) {
			return ctx.Err()
		}

		// a nil channel is never ready, so leaving send as nil switches off
		// the "hand out a job" case below when there is nothing to hand out
		var send chan<- *url.URL
		if next != nil && !cancelled {
			send = jobs
		}

		select {
		case send <- next:
			next = nil
			inFlight++
		case res := <-results:
			inFlight--
			c.handle(res)
		case <-ctx.Done():
			// loop round: stop handing out work, keep collecting results until inFlight is 0
		}
	}
}

// handle processes one finished page: it reports the page and queues its new same-host links
func (c *crawler) handle(res result) {
	// a failed page is reported, but does not stop the crawl
	if res.err != nil {
		c.report(Report{URL: urlnorm.Normalise(res.u), Err: res.err})
		return
	}

	r := Report{URL: urlnorm.Normalise(res.u)}
	for _, link := range pageLinks(res.u, res.page) {
		// every link is listed, including ones to other hosts
		r.Links = append(r.Links, urlnorm.Normalise(link))
		// only links on the seed's host are followed
		if urlnorm.IsSameHost(c.seedHost, link) {
			c.enqueue(link)
		}
	}
	c.report(r)
}

// enqueue adds u to the queue unless it has been seen before
func (c *crawler) enqueue(u *url.URL) {
	key := urlnorm.Normalise(u)
	// stop queueing new pages once the page limit is reached
	if c.maxPages > 0 && len(c.visited) >= c.maxPages {
		return
	}
	if c.visited[key] {
		return
	}
	c.visited[key] = true
	c.queue.push(u)
}

// worker fetches every URL it receives on jobs and sends the outcome on results
// It stops when jobs is closed
func worker(ctx context.Context, f Fetcher, jobs <-chan *url.URL, results chan<- result) {
	for u := range jobs {
		page, err := f.Fetch(ctx, u)
		results <- result{u: u, page: page, err: err}
	}
}

// pageLinks returns every crawlable link on page as a full URL, resolved against
// the page's <base> href if it has one, otherwise against u
// Links that cannot be resolved are skipped, so one bad href does not lose the rest
func pageLinks(u *url.URL, page Page) []*url.URL {
	// if the page's base href isn't empty, resolve it against the u
	base := u
	if page.BaseHref != "" {
		if b, err := urlnorm.ResolveURL(u, page.BaseHref); err == nil {
			base = b
		}
	}

	var links []*url.URL
	for _, href := range page.Hrefs {
		link, err := urlnorm.ResolveURL(base, href)
		// skip malformed hrefs and links that are not web pages
		if err != nil || !urlnorm.IsCrawlable(link) {
			continue
		}
		links = append(links, link)
	}
	return links
}
