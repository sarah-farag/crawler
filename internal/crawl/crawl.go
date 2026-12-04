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

// Crawl visits every page on seed's host, starting from seed, and calls report
// once for each page visited. Links to other hosts are reported but not followed.
func Crawl(ctx context.Context, seed *url.URL, f Fetcher, workers int, report func(Report)) error {
	if seed == nil {
		return errors.New("crawl: seed URL is required")
	}

	// only links on this host are followed
	seedHost := seed.Hostname()

	// mark pages visited when they are queued, so each page is fetched only once
	visited := map[string]bool{}
	visited[urlnorm.Normalise(seed)] = true

	q := &queue{}
	q.push(seed)

	for q.len() > 0 {
		if err := ctx.Err(); err != nil {
			return err
		}
		// get the next page from the queue
		u, _ := q.pop()

		// fetch the page and its extracted links
		page, err := f.Fetch(ctx, u)
		if err != nil {
			// a failed page is reported, but does not stop the crawl
			report(Report{URL: urlnorm.Normalise(u), Err: err})
			continue
		}
		// downloading the page worked, report the page
		r := Report{URL: urlnorm.Normalise(u)}

		for _, link := range pageLinks(u, page) {
			key := urlnorm.Normalise(link)
			// every link is listed, including ones to other hosts
			r.Links = append(r.Links, key)

			// only follow links on the seed's host that have not been seen before
			if !urlnorm.IsSameHost(seedHost, link) || visited[key] {
				continue
			}
			// mark this link as visited
			visited[key] = true
			// add the link to the queue so it can be fetched
			q.push(link)
		}
		report(r)

	}

	return nil
}

// pageLinks returns every crawlable link on page as a full URL, resolved against
// the page's <base> href if it has one, otherwise against u
// Links that cannot be resolved are skipped, so one bad href does not lose the rest.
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
