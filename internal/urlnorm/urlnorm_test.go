package urlnorm

import (
	"net/url"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Given a page at https://monzo.com/blog/
// When a link "post-1"  is resolved
// Then the full URL is the page folder plus "post-1"
func TestResolveURLWhenHrefIsRelativeShouldReturnURLInSameFolder(t *testing.T) {
	base := &url.URL{Scheme: "https", Host: "monzo.com", Path: "/blog/"}

	got, err := ResolveURL(base, "post-1")

	require.NoError(t, err)
	assert.Equal(t, "https://monzo.com/blog/post-1", got.String())
}

// Given a page at https://monzo.com/blog/
// When a link "../about"  is resolved
// Then the full URL points to /about at the site root
func TestResolveURLWhenHrefGoesUpAFolderShouldReturnParentPath(t *testing.T) {
	base := &url.URL{Scheme: "https", Host: "monzo.com", Path: "/blog/"}

	got, err := ResolveURL(base, "../about")

	require.NoError(t, err)
	assert.Equal(t, "https://monzo.com/about", got.String())
}

// Given a page deep inside the site at https://monzo.com/blog/2026/post
// When a root-relative link "/careers" is resolved
// Then the full URL starts from the site root
func TestResolveURLWhenHrefIsRootRelativeShouldReturnURLFromSiteRoot(t *testing.T) {
	base := &url.URL{Scheme: "https", Host: "monzo.com", Path: "/blog/2026/post"}

	got, err := ResolveURL(base, "/careers")

	require.NoError(t, err)
	assert.Equal(t, "https://monzo.com/careers", got.String())
}

// Given a page at https://monzo.com/
// When a protocol-relative link "//community.monzo.com/x" is resolved
// Then the full URL uses the page's scheme (https) with the other host
func TestResolveURLWhenHrefIsProtocolRelativeShouldReturnURLOnOtherHostWithPageScheme(t *testing.T) {
	base := &url.URL{Scheme: "https", Host: "monzo.com", Path: "/"}

	got, err := ResolveURL(base, "//community.monzo.com/x")

	require.NoError(t, err)
	assert.Equal(t, "https://community.monzo.com/x", got.String())
}

// Given a page at https://monzo.com/
// When an absolute link "https://twitter.com/monzo" is resolved
// Then the link is returned unchanged
func TestResolveURLWhenHrefIsAbsoluteShouldReturnItUnchanged(t *testing.T) {
	base := &url.URL{Scheme: "https", Host: "monzo.com", Path: "/"}

	got, err := ResolveURL(base, "https://twitter.com/monzo")

	require.NoError(t, err)
	assert.Equal(t, "https://twitter.com/monzo", got.String())
}

// Given a page at https://monzo.com/blog/
// When a query-only link "?page=2" is resolved
// Then the full URL keeps the page's path and adds the query
func TestResolveURLWhenHrefIsQueryOnlyShouldKeepPagePathAndAddQuery(t *testing.T) {
	base := &url.URL{Scheme: "https", Host: "monzo.com", Path: "/blog/"}

	got, err := ResolveURL(base, "?page=2")

	require.NoError(t, err)
	assert.Equal(t, "https://monzo.com/blog/?page=2", got.String())
}

// Given a page at https://monzo.com/blog/
// When a fragment-only link "#team" is resolved
// Then the full URL is the same page with the fragment kept (Normalise removes it later)
func TestResolveURLWhenHrefIsFragmentOnlyShouldKeepPageAndFragment(t *testing.T) {
	base := &url.URL{Scheme: "https", Host: "monzo.com", Path: "/blog/"}

	got, err := ResolveURL(base, "#team")

	require.NoError(t, err)
	assert.Equal(t, "https://monzo.com/blog/#team", got.String())
}

// Given a page at https://monzo.com/blog/
// When an empty link "" is resolved
// Then the full URL is the page itself, as a browser would do
func TestResolveURLWhenHrefIsEmptyShouldReturnPageItself(t *testing.T) {
	base := &url.URL{Scheme: "https", Host: "monzo.com", Path: "/blog/"}

	got, err := ResolveURL(base, "")

	require.NoError(t, err)
	assert.Equal(t, "https://monzo.com/blog/", got.String())
}

// Given a page at https://monzo.com/
// When a "mailto:" link is resolved
// Then it is returned as-is with no error (deciding whether to crawl it is another function's job)
func TestResolveURLWhenHrefIsMailtoShouldReturnItWithoutError(t *testing.T) {
	base := &url.URL{Scheme: "https", Host: "monzo.com", Path: "/"}

	got, err := ResolveURL(base, "mailto:hi@monzo.com")

	require.NoError(t, err)
	assert.Equal(t, "mailto:hi@monzo.com", got.String())
}

// Given a page at https://monzo.com/
// When a malformed link with a bad escape "%zz" is resolved
// Then an error is returned, no URL is returned, and the error names the bad link
func TestResolveURLWhenHrefHasInvalidEscapeShouldReturnError(t *testing.T) {
	base := &url.URL{Scheme: "https", Host: "monzo.com", Path: "/"}

	got, err := ResolveURL(base, "%zz")

	require.Error(t, err)
	assert.Nil(t, got, "no URL should be returned on error")
	assert.ErrorContains(t, err, "%zz", "error should name the bad href")
}

// Given a page URL that will be reused for every link on that page
// When a link is resolved against it
// Then the page URL itself is left unchanged
func TestResolveURLWhenCalledShouldNotModifyBaseURL(t *testing.T) {
	base := &url.URL{Scheme: "https", Host: "monzo.com", Path: "/blog/"}

	_, err := ResolveURL(base, "../about")

	require.NoError(t, err)
	assert.Equal(t, "https://monzo.com/blog/", base.String(), "base URL should not be modified")
}

// Given a URL with an upper-case scheme and host
// When it is normalised
// Then the scheme and host are lower-cased
func TestNormaliseWhenSchemeAndHostAreUpperCaseShouldLowerCaseThem(t *testing.T) {
	u := &url.URL{Scheme: "HTTPS", Host: "MONZO.com", Path: "/about"}

	got := Normalise(u)

	assert.Equal(t, "https://monzo.com/about", got)
}

// Given a URL whose path has capital letters
// When it is normalised
// Then the path keeps its case, because paths are case-sensitive
func TestNormaliseWhenPathHasUpperCaseShouldKeepPathCase(t *testing.T) {
	u := &url.URL{Scheme: "https", Host: "monzo.com", Path: "/About"}

	got := Normalise(u)

	assert.Equal(t, "https://monzo.com/About", got)
}

// Given a URL with a fragment "#team"
// When it is normalised
// Then the fragment is removed, because it points to the same page
func TestNormaliseWhenURLHasFragmentShouldRemoveIt(t *testing.T) {
	u := &url.URL{Scheme: "https", Host: "monzo.com", Path: "/about", Fragment: "team"}

	got := Normalise(u)

	assert.Equal(t, "https://monzo.com/about", got)
}

// Given a URL with no path, such as https://monzo.com
// When it is normalised
// Then the path becomes "/", the same homepage
func TestNormaliseWhenPathIsEmptyShouldReturnRootPath(t *testing.T) {
	u := &url.URL{Scheme: "https", Host: "monzo.com"}

	got := Normalise(u)

	assert.Equal(t, "https://monzo.com/", got)
}

// Given an https URL with the default port :443
// When it is normalised
// Then the port is removed
func TestNormaliseWhenHTTPSHasDefaultPortShouldRemovePort(t *testing.T) {
	u := &url.URL{Scheme: "https", Host: "monzo.com:443", Path: "/about"}

	got := Normalise(u)

	assert.Equal(t, "https://monzo.com/about", got)
}

// Given an http URL with the default port :80
// When it is normalised
// Then the port is removed
func TestNormaliseWhenHTTPHasDefaultPortShouldRemovePort(t *testing.T) {
	u := &url.URL{Scheme: "http", Host: "monzo.com:80", Path: "/about"}

	got := Normalise(u)

	assert.Equal(t, "http://monzo.com/about", got)
}

// Given a URL with a non-default port :8080
// When it is normalised
// Then the port is kept, because it is a different server
func TestNormaliseWhenPortIsNotDefaultShouldKeepPort(t *testing.T) {
	u := &url.URL{Scheme: "https", Host: "monzo.com:8080", Path: "/about"}

	got := Normalise(u)

	assert.Equal(t, "https://monzo.com:8080/about", got)
}

// Given a URL with a query "?page=2"
// When it is normalised
// Then the query is kept, because it can change the page's content
func TestNormaliseWhenURLHasQueryShouldKeepIt(t *testing.T) {
	u := &url.URL{Scheme: "https", Host: "monzo.com", Path: "/blog", RawQuery: "page=2"}

	got := Normalise(u)

	assert.Equal(t, "https://monzo.com/blog?page=2", got)
}

// Given a URL that the caller will keep using
// When it is normalised
// Then the caller's URL is left unchanged
func TestNormaliseWhenCalledShouldNotModifyInputURL(t *testing.T) {
	u := &url.URL{Scheme: "HTTPS", Host: "MONZO.com:443", Path: "", Fragment: "team"}

	_ = Normalise(u)

	assert.Equal(t, "HTTPS://MONZO.com:443#team", u.String(), "input URL should not be modified")
}

// Given a URL that has already been normalised
// When it is normalised again
// Then the result is the same, so keys stay stable (idempotent)
func TestNormaliseWhenAlreadyNormalisedShouldReturnSameKey(t *testing.T) {
	first := Normalise(&url.URL{Scheme: "HTTPS", Host: "MONZO.com:443", Path: "/about", Fragment: "team"})
	parsed, err := url.Parse(first)
	require.NoError(t, err)

	second := Normalise(parsed)

	assert.Equal(t, first, second)
}

// Given the seed host "monzo.com"
// When a link on exactly that host is checked
// Then it is in scope
func TestIsSameHostWhenHostMatchesShouldReturnTrue(t *testing.T) {
	u := &url.URL{Scheme: "https", Host: "monzo.com", Path: "/about"}

	assert.True(t, IsSameHost("monzo.com", u))
}

// Given the seed host "monzo.com"
// When a link on "MONZO.com" (different case) is checked
// Then it is in scope, because host names are case-insensitive
func TestIsSameHostWhenHostDiffersOnlyInCaseShouldReturnTrue(t *testing.T) {
	u := &url.URL{Scheme: "https", Host: "MONZO.com", Path: "/about"}

	assert.True(t, IsSameHost("monzo.com", u))
}

// Given the seed host "monzo.com"
// When a link on the same host with a port is checked
// Then it is in scope, because the port does not change the site
func TestIsSameHostWhenHostHasPortShouldReturnTrue(t *testing.T) {
	u := &url.URL{Scheme: "https", Host: "monzo.com:8080", Path: "/about"}

	assert.True(t, IsSameHost("monzo.com", u))
}

// Given the seed host "monzo.com"
// When a link on the same host over http is checked
// Then it is in scope, because the scheme does not change the site
func TestIsSameHostWhenSchemeIsHTTPShouldReturnTrue(t *testing.T) {
	u := &url.URL{Scheme: "http", Host: "monzo.com", Path: "/about"}

	assert.True(t, IsSameHost("monzo.com", u))
}

// Given the seed host "monzo.com"
// When a link on "www.monzo.com" is checked
// Then it is out of scope, because a subdomain is a different host
func TestIsSameHostWhenHostIsWWWSubdomainShouldReturnFalse(t *testing.T) {
	u := &url.URL{Scheme: "https", Host: "www.monzo.com", Path: "/"}

	assert.False(t, IsSameHost("monzo.com", u))
}

// Given the seed host "monzo.com"
// When a link on "community.monzo.com" is checked
// Then it is out of scope, as the brief requires
func TestIsSameHostWhenHostIsOtherSubdomainShouldReturnFalse(t *testing.T) {
	u := &url.URL{Scheme: "https", Host: "community.monzo.com", Path: "/"}

	assert.False(t, IsSameHost("monzo.com", u))
}

// Given the seed host "monzo.com"
// When a link to another site "twitter.com" is checked
// Then it is out of scope
func TestIsSameHostWhenHostIsExternalSiteShouldReturnFalse(t *testing.T) {
	u := &url.URL{Scheme: "https", Host: "twitter.com", Path: "/monzo"}

	assert.False(t, IsSameHost("monzo.com", u))
}

// Given an https link with a host
// When it is checked
// Then it is crawlable
func TestIsCrawlableWhenSchemeIsHTTPSShouldReturnTrue(t *testing.T) {
	u := &url.URL{Scheme: "https", Host: "monzo.com", Path: "/"}

	assert.True(t, IsCrawlable(u))
}

// Given an http link with a host
// When it is checked
// Then it is crawlable
func TestIsCrawlableWhenSchemeIsHTTPShouldReturnTrue(t *testing.T) {
	u := &url.URL{Scheme: "http", Host: "monzo.com", Path: "/"}

	assert.True(t, IsCrawlable(u))
}

// Given a link with an upper-case scheme "HTTPS"
// When it is checked
// Then it is crawlable, because schemes are case-insensitive
func TestIsCrawlableWhenSchemeIsUpperCaseShouldReturnTrue(t *testing.T) {
	u := &url.URL{Scheme: "HTTPS", Host: "monzo.com", Path: "/"}

	assert.True(t, IsCrawlable(u))
}

// Given a "mailto:" link
// When it is checked
// Then it is not crawlable, because it is an email address, not a page
func TestIsCrawlableWhenSchemeIsMailtoShouldReturnFalse(t *testing.T) {
	u := &url.URL{Scheme: "mailto", Opaque: "hi@monzo.com"}

	assert.False(t, IsCrawlable(u))
}

// Given a "javascript:" link
// When it is checked
// Then it is not crawlable, because it runs code instead of pointing to a page
func TestIsCrawlableWhenSchemeIsJavascriptShouldReturnFalse(t *testing.T) {
	u := &url.URL{Scheme: "javascript", Opaque: "void(0)"}

	assert.False(t, IsCrawlable(u))
}

// Given a "tel:" link
// When it is checked
// Then it is not crawlable, because it is a phone number
func TestIsCrawlableWhenSchemeIsTelShouldReturnFalse(t *testing.T) {
	u := &url.URL{Scheme: "tel", Opaque: "+442000000000"}

	assert.False(t, IsCrawlable(u))
}

// Given an "ftp://" link
// When it is checked
// Then it is not crawlable, because the crawler only speaks HTTP
func TestIsCrawlableWhenSchemeIsFTPShouldReturnFalse(t *testing.T) {
	u := &url.URL{Scheme: "ftp", Host: "files.monzo.com", Path: "/report.pdf"}

	assert.False(t, IsCrawlable(u))
}

// Given an https link with no host, such as "https:foo"
// When it is checked
// Then it is not crawlable, because there is nowhere to send the request
func TestIsCrawlableWhenHostIsEmptyShouldReturnFalse(t *testing.T) {
	u := &url.URL{Scheme: "https", Opaque: "foo"}

	assert.False(t, IsCrawlable(u))
}
