package crawl

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"

	"github.com/sarah-farag/crawler/internal/fetch"
	"github.com/sarah-farag/crawler/internal/urlnorm"
)

// urlMatcher matches a *url.URL argument by its normalised form,
// so that "/a#top" and "/a" count as the same page, as they do in the crawler.
type urlMatcher struct {
	want string
}

func (m urlMatcher) Matches(x any) bool {
	u, ok := x.(*url.URL)
	return ok && urlnorm.Normalise(u) == m.want
}

func (m urlMatcher) String() string {
	return "is URL " + m.want
}

// pageURL builds a matcher for the page at raw.
func pageURL(raw string) urlMatcher {
	return urlMatcher{want: raw}
}

// recorder collects every report the crawler makes, in order and by URL.
type recorder struct {
	order []string
	byURL map[string]Report
}

func (r *recorder) report(rep Report) {
	if r.byURL == nil {
		r.byURL = map[string]Report{}
	}
	r.order = append(r.order, rep.URL)
	r.byURL[rep.URL] = rep
}

var seed = &url.URL{Scheme: "https", Host: "monzo.com", Path: "/"}

// Given a site with a single page and no links
// When it is crawled
// Then that one page is fetched once and reported with no links
func TestCrawlWhenSiteHasOnePageShouldReportOnlyThatPage(t *testing.T) {
	m := NewMockFetcher(gomock.NewController(t))
	m.EXPECT().Fetch(gomock.Any(), pageURL("https://monzo.com/")).Return(Page{StatusCode: 200}, nil)
	rec := &recorder{}

	err := Crawl(context.Background(), seed, m, 1, 0, rec.report)

	require.NoError(t, err)
	assert.Equal(t, []string{"https://monzo.com/"}, rec.order)
	assert.Empty(t, rec.byURL["https://monzo.com/"].Links)
}

// Given a home page linking to two pages on the same host
// When it is crawled
// Then all three pages are reported in the order they were found, with full link URLs
func TestCrawlWhenPagesLinkOnSameHostShouldVisitAllInOrder(t *testing.T) {
	m := NewMockFetcher(gomock.NewController(t))
	m.EXPECT().Fetch(gomock.Any(), pageURL("https://monzo.com/")).Return(Page{StatusCode: 200, Hrefs: []string{"/about", "blog"}}, nil)
	m.EXPECT().Fetch(gomock.Any(), pageURL("https://monzo.com/about")).Return(Page{StatusCode: 200}, nil)
	m.EXPECT().Fetch(gomock.Any(), pageURL("https://monzo.com/blog")).Return(Page{StatusCode: 200}, nil)
	rec := &recorder{}

	err := Crawl(context.Background(), seed, m, 1, 0, rec.report)

	require.NoError(t, err)
	assert.Equal(t, []string{"https://monzo.com/", "https://monzo.com/about", "https://monzo.com/blog"}, rec.order)
	assert.Equal(t, []string{"https://monzo.com/about", "https://monzo.com/blog"}, rec.byURL["https://monzo.com/"].Links)
}

// Given pages that link in a circle (home -> a -> b -> home)
// When it is crawled
// Then the crawl ends and each page is fetched exactly once
func TestCrawlWhenPagesLinkInACycleShouldFetchEachPageOnce(t *testing.T) {
	m := NewMockFetcher(gomock.NewController(t))
	m.EXPECT().Fetch(gomock.Any(), pageURL("https://monzo.com/")).Return(Page{StatusCode: 200, Hrefs: []string{"/a"}}, nil)
	m.EXPECT().Fetch(gomock.Any(), pageURL("https://monzo.com/a")).Return(Page{StatusCode: 200, Hrefs: []string{"/b"}}, nil)
	m.EXPECT().Fetch(gomock.Any(), pageURL("https://monzo.com/b")).Return(Page{StatusCode: 200, Hrefs: []string{"/"}}, nil)
	rec := &recorder{}

	err := Crawl(context.Background(), seed, m, 1, 0, rec.report)

	require.NoError(t, err)
	assert.Len(t, rec.order, 3)
}

// Given several pages that all link to the same page
// When it is crawled
// Then that page is fetched only once
func TestCrawlWhenManyPagesLinkToSamePageShouldFetchItOnce(t *testing.T) {
	m := NewMockFetcher(gomock.NewController(t))
	m.EXPECT().Fetch(gomock.Any(), pageURL("https://monzo.com/")).Return(Page{StatusCode: 200, Hrefs: []string{"/a", "/b", "/shared", "/shared"}}, nil)
	m.EXPECT().Fetch(gomock.Any(), pageURL("https://monzo.com/a")).Return(Page{StatusCode: 200, Hrefs: []string{"/shared"}}, nil)
	m.EXPECT().Fetch(gomock.Any(), pageURL("https://monzo.com/b")).Return(Page{StatusCode: 200, Hrefs: []string{"/shared"}}, nil)
	m.EXPECT().Fetch(gomock.Any(), pageURL("https://monzo.com/shared")).Return(Page{StatusCode: 200}, nil)
	rec := &recorder{}

	err := Crawl(context.Background(), seed, m, 1, 0, rec.report)

	require.NoError(t, err)
	assert.Len(t, rec.order, 4)
}

// Given links to the same page with different fragments (#top, #bottom)
// When it is crawled
// Then the page is fetched once and every link is listed without its fragment
func TestCrawlWhenLinksDifferOnlyByFragmentShouldFetchPageOnce(t *testing.T) {
	m := NewMockFetcher(gomock.NewController(t))
	m.EXPECT().Fetch(gomock.Any(), pageURL("https://monzo.com/")).Return(Page{StatusCode: 200, Hrefs: []string{"/a#top", "/a#bottom", "/a"}}, nil)
	m.EXPECT().Fetch(gomock.Any(), pageURL("https://monzo.com/a")).Return(Page{StatusCode: 200}, nil)
	rec := &recorder{}

	err := Crawl(context.Background(), seed, m, 1, 0, rec.report)

	require.NoError(t, err)
	assert.Equal(t, []string{"https://monzo.com/a", "https://monzo.com/a", "https://monzo.com/a"}, rec.byURL["https://monzo.com/"].Links)
}

// Given a page linking to an external site
// When it is crawled
// Then the external link is listed but never fetched (any fetch of it would fail the test)
func TestCrawlWhenLinkIsExternalShouldListButNotFetchIt(t *testing.T) {
	m := NewMockFetcher(gomock.NewController(t))
	m.EXPECT().Fetch(gomock.Any(), pageURL("https://monzo.com/")).Return(Page{StatusCode: 200, Hrefs: []string{"https://twitter.com/monzo", "/a"}}, nil)
	m.EXPECT().Fetch(gomock.Any(), pageURL("https://monzo.com/a")).Return(Page{StatusCode: 200}, nil)
	rec := &recorder{}

	err := Crawl(context.Background(), seed, m, 1, 0, rec.report)

	require.NoError(t, err)
	assert.Contains(t, rec.byURL["https://monzo.com/"].Links, "https://twitter.com/monzo")
}

// Given a page linking to subdomains (www. and community.)
// When it is crawled
// Then the subdomain links are listed but not followed, as the brief requires
func TestCrawlWhenLinkIsSubdomainShouldListButNotFetchIt(t *testing.T) {
	m := NewMockFetcher(gomock.NewController(t))
	m.EXPECT().Fetch(gomock.Any(), pageURL("https://monzo.com/")).Return(Page{StatusCode: 200, Hrefs: []string{"https://www.monzo.com/", "https://community.monzo.com/x"}}, nil)
	rec := &recorder{}

	err := Crawl(context.Background(), seed, m, 1, 0, rec.report)

	require.NoError(t, err)
	assert.Equal(t, []string{"https://www.monzo.com/", "https://community.monzo.com/x"}, rec.byURL["https://monzo.com/"].Links)
}

// Given a page with a mailto: link and a malformed href
// When it is crawled
// Then neither is listed, and the valid link is still followed
func TestCrawlWhenLinksAreNotCrawlableShouldSkipThem(t *testing.T) {
	m := NewMockFetcher(gomock.NewController(t))
	m.EXPECT().Fetch(gomock.Any(), pageURL("https://monzo.com/")).Return(Page{StatusCode: 200, Hrefs: []string{"mailto:hi@monzo.com", "%zz", "/a"}}, nil)
	m.EXPECT().Fetch(gomock.Any(), pageURL("https://monzo.com/a")).Return(Page{StatusCode: 200}, nil)
	rec := &recorder{}

	err := Crawl(context.Background(), seed, m, 1, 0, rec.report)

	require.NoError(t, err)
	assert.Equal(t, []string{"https://monzo.com/a"}, rec.byURL["https://monzo.com/"].Links)
}

// Given a page that fails to download, next to one that works
// When it is crawled
// Then the failed page is reported with its error and the crawl carries on
func TestCrawlWhenPageFailsShouldReportErrorAndContinue(t *testing.T) {
	boom := errors.New("connection reset")
	m := NewMockFetcher(gomock.NewController(t))
	m.EXPECT().Fetch(gomock.Any(), pageURL("https://monzo.com/")).Return(Page{StatusCode: 200, Hrefs: []string{"/broken", "/ok"}}, nil)
	m.EXPECT().Fetch(gomock.Any(), pageURL("https://monzo.com/broken")).Return(Page{}, boom)
	m.EXPECT().Fetch(gomock.Any(), pageURL("https://monzo.com/ok")).Return(Page{StatusCode: 200}, nil)
	rec := &recorder{}

	err := Crawl(context.Background(), seed, m, 1, 0, rec.report)

	require.NoError(t, err)
	assert.ErrorIs(t, rec.byURL["https://monzo.com/broken"].Err, boom)
	assert.NoError(t, rec.byURL["https://monzo.com/ok"].Err)
	assert.Len(t, rec.order, 3)
}

// Given a link to a page that answers 404
// When it is crawled
// Then the page is reported with a status error and the crawl finishes normally
func TestCrawlWhenLinkedPageIsMissingShouldReportStatusError(t *testing.T) {
	m := NewMockFetcher(gomock.NewController(t))
	m.EXPECT().Fetch(gomock.Any(), pageURL("https://monzo.com/")).Return(Page{StatusCode: 200, Hrefs: []string{"/missing"}}, nil)
	m.EXPECT().Fetch(gomock.Any(), pageURL("https://monzo.com/missing")).Return(Page{StatusCode: 404}, fetch.ErrUnexpectedStatus)
	rec := &recorder{}

	err := Crawl(context.Background(), seed, m, 1, 0, rec.report)

	require.NoError(t, err)
	assert.ErrorIs(t, rec.byURL["https://monzo.com/missing"].Err, fetch.ErrUnexpectedStatus)
}

// Given a page with a <base href> pointing to /blog/
// When it is crawled
// Then its relative links are resolved against /blog/, not the page's own address
func TestCrawlWhenPageHasBaseHrefShouldResolveLinksAgainstIt(t *testing.T) {
	m := NewMockFetcher(gomock.NewController(t))
	m.EXPECT().Fetch(gomock.Any(), pageURL("https://monzo.com/")).Return(Page{StatusCode: 200, Hrefs: []string{"post-1"}, BaseHref: "https://monzo.com/blog/"}, nil)
	m.EXPECT().Fetch(gomock.Any(), pageURL("https://monzo.com/blog/post-1")).Return(Page{StatusCode: 200}, nil)
	rec := &recorder{}

	err := Crawl(context.Background(), seed, m, 1, 0, rec.report)

	require.NoError(t, err)
	assert.Equal(t, []string{"https://monzo.com/blog/post-1"}, rec.byURL["https://monzo.com/"].Links)
}

// Given a page whose <base href> is malformed
// When it is crawled
// Then links are resolved against the page's own address instead
func TestCrawlWhenBaseHrefIsMalformedShouldFallBackToPageURL(t *testing.T) {
	m := NewMockFetcher(gomock.NewController(t))
	m.EXPECT().Fetch(gomock.Any(), pageURL("https://monzo.com/")).Return(Page{StatusCode: 200, Hrefs: []string{"about"}, BaseHref: "%zz"}, nil)
	m.EXPECT().Fetch(gomock.Any(), pageURL("https://monzo.com/about")).Return(Page{StatusCode: 200}, nil)
	rec := &recorder{}

	err := Crawl(context.Background(), seed, m, 1, 0, rec.report)

	require.NoError(t, err)
	assert.Equal(t, []string{"https://monzo.com/about"}, rec.byURL["https://monzo.com/"].Links)
}

// Given a context that is already cancelled, as after Ctrl-C
// When a crawl is started
// Then it stops straight away with a cancellation error and fetches nothing
func TestCrawlWhenContextIsCancelledShouldStopWithoutFetching(t *testing.T) {
	m := NewMockFetcher(gomock.NewController(t)) // no EXPECT: any fetch fails the test
	rec := &recorder{}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	err := Crawl(ctx, seed, m, 1, 0, rec.report)

	assert.ErrorIs(t, err, context.Canceled)
	assert.Empty(t, rec.order)
}

// Given no seed URL
// When a crawl is started
// Then an error is returned and nothing is fetched
func TestCrawlWhenSeedIsNilShouldReturnError(t *testing.T) {
	m := NewMockFetcher(gomock.NewController(t)) // no EXPECT: any fetch fails the test
	rec := &recorder{}

	err := Crawl(context.Background(), nil, m, 1, 0, rec.report)

	assert.Error(t, err)
}

// Given 50 pages that link to their neighbours and back to the home page, and 8 workers
// When it is crawled
// Then every page is fetched exactly once and reported once
func TestCrawlWhenManyWorkersShouldFetchEachPageExactlyOnce(t *testing.T) {
	m := NewMockFetcher(gomock.NewController(t))
	const pages = 50
	m.EXPECT().Fetch(gomock.Any(), pageURL("https://monzo.com/")).Return(Page{StatusCode: 200, Hrefs: []string{"/p0"}}, nil)
	for i := 0; i < pages; i++ {
		next := fmt.Sprintf("/p%d", (i+1)%pages)
		prev := fmt.Sprintf("/p%d", (i+pages-1)%pages)
		m.EXPECT().Fetch(gomock.Any(), pageURL(fmt.Sprintf("https://monzo.com/p%d", i))).
			Return(Page{StatusCode: 200, Hrefs: []string{next, prev, "/"}}, nil)
	}
	rec := &recorder{}

	err := Crawl(context.Background(), seed, m, 8, 0, rec.report)

	require.NoError(t, err)
	assert.Len(t, rec.order, pages+1)
}

// Given a home page linking to 20 slow pages, and 4 workers
// When it is crawled
// Then no more than 4 pages are ever being downloaded at the same time
func TestCrawlWhenWorkersAreLimitedShouldNeverExceedWorkerCount(t *testing.T) {
	m := NewMockFetcher(gomock.NewController(t))
	var hrefs []string
	for i := 0; i < 20; i++ {
		hrefs = append(hrefs, fmt.Sprintf("/p%d", i))
	}
	var current, highest atomic.Int64
	m.EXPECT().Fetch(gomock.Any(), gomock.Any()).DoAndReturn(func(ctx context.Context, u *url.URL) (Page, error) {
		// count this fetch as running, and remember the highest count ever seen
		now := current.Add(1)
		defer current.Add(-1)
		for {
			seen := highest.Load()
			if now <= seen || highest.CompareAndSwap(seen, now) {
				break
			}
		}
		time.Sleep(5 * time.Millisecond)
		if u.Path == "/" {
			return Page{StatusCode: 200, Hrefs: hrefs}, nil
		}
		return Page{StatusCode: 200}, nil
	}).Times(21)
	rec := &recorder{}

	err := Crawl(context.Background(), seed, m, 4, 0, rec.report)

	require.NoError(t, err)
	assert.LessOrEqual(t, highest.Load(), int64(4))
	assert.Len(t, rec.order, 21)
}

// Given a slow home page whose links only arrive after the queue is already empty, and 4 workers
// When it is crawled
// Then the crawl waits for it and still visits the linked pages, instead of ending early
func TestCrawlWhenQueueIsEmptyButWorkerIsBusyShouldNotEndEarly(t *testing.T) {
	m := NewMockFetcher(gomock.NewController(t))
	m.EXPECT().Fetch(gomock.Any(), pageURL("https://monzo.com/")).DoAndReturn(func(ctx context.Context, u *url.URL) (Page, error) {
		time.Sleep(50 * time.Millisecond)
		return Page{StatusCode: 200, Hrefs: []string{"/a", "/b"}}, nil
	})
	m.EXPECT().Fetch(gomock.Any(), pageURL("https://monzo.com/a")).Return(Page{StatusCode: 200}, nil)
	m.EXPECT().Fetch(gomock.Any(), pageURL("https://monzo.com/b")).Return(Page{StatusCode: 200}, nil)
	rec := &recorder{}

	err := Crawl(context.Background(), seed, m, 4, 0, rec.report)

	require.NoError(t, err)
	assert.Len(t, rec.order, 3)
}

// Given a crawl in progress whose downloads only finish when cancelled
// When the crawl is cancelled part-way, as with Ctrl-C
// Then Crawl returns promptly with a cancellation error instead of hanging
func TestCrawlWhenCancelledMidCrawlShouldStopPromptly(t *testing.T) {
	m := NewMockFetcher(gomock.NewController(t))
	var hrefs []string
	for i := 0; i < 10; i++ {
		hrefs = append(hrefs, fmt.Sprintf("/p%d", i))
	}
	m.EXPECT().Fetch(gomock.Any(), pageURL("https://monzo.com/")).Return(Page{StatusCode: 200, Hrefs: hrefs}, nil)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	started := make(chan struct{})
	var once sync.Once
	m.EXPECT().Fetch(gomock.Any(), gomock.Any()).DoAndReturn(func(ctx context.Context, u *url.URL) (Page, error) {
		// signal that downloads are running, then wait until the crawl is cancelled
		once.Do(func() { close(started) })
		<-ctx.Done()
		return Page{}, ctx.Err()
	}).AnyTimes()
	rec := &recorder{}

	done := make(chan error)
	go func() { done <- Crawl(ctx, seed, m, 4, 0, rec.report) }()
	<-started
	cancel()

	select {
	case err := <-done:
		assert.ErrorIs(t, err, context.Canceled)
	case <-time.After(2 * time.Second):
		t.Fatal("crawl did not stop within 2 seconds of being cancelled")
	}
}

// Given a home page linking to three pages and a limit of 2 pages
// When it is crawled
// Then only the home page and the first link are fetched (any other fetch fails the test)
func TestCrawlWhenMaxPagesIsReachedShouldStopQueueing(t *testing.T) {
	m := NewMockFetcher(gomock.NewController(t))
	m.EXPECT().Fetch(gomock.Any(), pageURL("https://monzo.com/")).Return(Page{StatusCode: 200, Hrefs: []string{"/a", "/b", "/c"}}, nil)
	m.EXPECT().Fetch(gomock.Any(), pageURL("https://monzo.com/a")).Return(Page{StatusCode: 200}, nil)
	rec := &recorder{}

	err := Crawl(context.Background(), seed, m, 1, 2, rec.report)

	require.NoError(t, err)
	assert.Equal(t, []string{"https://monzo.com/", "https://monzo.com/a"}, rec.order)
}

// Given a limit of 2 pages
// When a page links to pages beyond the limit
// Then those links are still listed in its report, just not visited
func TestCrawlWhenMaxPagesIsReachedShouldStillListAllLinks(t *testing.T) {
	m := NewMockFetcher(gomock.NewController(t))
	m.EXPECT().Fetch(gomock.Any(), pageURL("https://monzo.com/")).Return(Page{StatusCode: 200, Hrefs: []string{"/a", "/b"}}, nil)
	m.EXPECT().Fetch(gomock.Any(), pageURL("https://monzo.com/a")).Return(Page{StatusCode: 200}, nil)
	rec := &recorder{}

	err := Crawl(context.Background(), seed, m, 1, 2, rec.report)

	require.NoError(t, err)
	assert.Equal(t, []string{"https://monzo.com/a", "https://monzo.com/b"}, rec.byURL["https://monzo.com/"].Links)
}
