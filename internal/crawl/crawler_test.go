package crawl

import (
	"context"
	"errors"
	"net/url"
	"testing"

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

	err := Crawl(context.Background(), seed, m, 1, rec.report)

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

	err := Crawl(context.Background(), seed, m, 1, rec.report)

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

	err := Crawl(context.Background(), seed, m, 1, rec.report)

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

	err := Crawl(context.Background(), seed, m, 1, rec.report)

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

	err := Crawl(context.Background(), seed, m, 1, rec.report)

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

	err := Crawl(context.Background(), seed, m, 1, rec.report)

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

	err := Crawl(context.Background(), seed, m, 1, rec.report)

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

	err := Crawl(context.Background(), seed, m, 1, rec.report)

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

	err := Crawl(context.Background(), seed, m, 1, rec.report)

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

	err := Crawl(context.Background(), seed, m, 1, rec.report)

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

	err := Crawl(context.Background(), seed, m, 1, rec.report)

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

	err := Crawl(context.Background(), seed, m, 1, rec.report)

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

	err := Crawl(ctx, seed, m, 1, rec.report)

	assert.ErrorIs(t, err, context.Canceled)
	assert.Empty(t, rec.order)
}

// Given no seed URL
// When a crawl is started
// Then an error is returned and nothing is fetched
func TestCrawlWhenSeedIsNilShouldReturnError(t *testing.T) {
	m := NewMockFetcher(gomock.NewController(t)) // no EXPECT: any fetch fails the test
	rec := &recorder{}

	err := Crawl(context.Background(), nil, m, 1, rec.report)

	assert.Error(t, err)
}
