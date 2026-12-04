package extract

import (
	"errors"
	"strings"
	"testing"
	"testing/iotest"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Given a page with one link
// When its links are extracted
// Then that link's href is returned
func TestLinksWhenPageHasOneLinkShouldReturnIt(t *testing.T) {
	page := `<html><body><a href="post-1">First post</a></body></html>`

	got, err := Links(strings.NewReader(page))

	require.NoError(t, err)
	assert.Equal(t, []string{"post-1"}, got.Hrefs)
}

// Given a page with several links
// When its links are extracted
// Then all hrefs are returned in the order they appear
func TestLinksWhenPageHasSeveralLinksShouldReturnThemInDocumentOrder(t *testing.T) {
	page := `<a href="/a">A</a><p>text</p><a href="/b">B</a><a href="https://twitter.com/monzo">C</a>`

	got, err := Links(strings.NewReader(page))

	require.NoError(t, err)
	assert.Equal(t, []string{"/a", "/b", "https://twitter.com/monzo"}, got.Hrefs)
}

// Given a page with no links
// When its links are extracted
// Then no hrefs are returned and there is no error
func TestLinksWhenPageHasNoLinksShouldReturnEmpty(t *testing.T) {
	page := `<html><body><p>Nothing to see here</p></body></html>`

	got, err := Links(strings.NewReader(page))

	require.NoError(t, err)
	assert.Empty(t, got.Hrefs)
}

// Given an empty page
// When its links are extracted
// Then no hrefs, no base href and no error are returned
func TestLinksWhenPageIsEmptyShouldReturnEmptyResult(t *testing.T) {
	got, err := Links(strings.NewReader(""))

	require.NoError(t, err)
	assert.Empty(t, got.Hrefs)
	assert.Empty(t, got.BaseHref)
}

// Given <a> tags that have other attributes but no href
// When its links are extracted
// Then they are skipped
func TestLinksWhenAnchorHasNoHrefShouldSkipIt(t *testing.T) {
	page := `<a name="top">Top</a><a id="x" class="y">No link</a><a href="/real">Real</a>`

	got, err := Links(strings.NewReader(page))

	require.NoError(t, err)
	assert.Equal(t, []string{"/real"}, got.Hrefs)
}

// Given an <a> tag with no attributes at all
// When its links are extracted
// Then it is skipped
func TestLinksWhenAnchorHasNoAttributesShouldSkipIt(t *testing.T) {
	page := `<a>Plain</a><a href="/real">Real</a>`

	got, err := Links(strings.NewReader(page))

	require.NoError(t, err)
	assert.Equal(t, []string{"/real"}, got.Hrefs)
}

// Given an <a> tag where href is not the first attribute
// When its links are extracted
// Then the href is still found
func TestLinksWhenHrefIsNotFirstAttributeShouldStillFindIt(t *testing.T) {
	page := `<a class="nav" id="x" href="/about">About</a>`

	got, err := Links(strings.NewReader(page))

	require.NoError(t, err)
	assert.Equal(t, []string{"/about"}, got.Hrefs)
}

// Given an invalid <a> tag with two href attributes
// When its links are extracted
// Then only the first href is returned, as browsers do
func TestLinksWhenAnchorHasTwoHrefsShouldReturnFirst(t *testing.T) {
	page := `<a href="/first" href="/second">Link</a>`

	got, err := Links(strings.NewReader(page))

	require.NoError(t, err)
	assert.Equal(t, []string{"/first"}, got.Hrefs)
}

// Given a link written in upper case, such as <A HREF="/about">
// When its links are extracted
// Then it is found, because HTML tags are case-insensitive
func TestLinksWhenTagIsUpperCaseShouldStillFindLink(t *testing.T) {
	page := `<A HREF="/about">About</A>`

	got, err := Links(strings.NewReader(page))

	require.NoError(t, err)
	assert.Equal(t, []string{"/about"}, got.Hrefs)
}

// Given a link whose href contains an HTML entity "&amp;"
// When its links are extracted
// Then the href is returned un-escaped, with a plain "&"
func TestLinksWhenHrefHasHTMLEntityShouldUnescapeIt(t *testing.T) {
	page := `<a href="/search?a=1&amp;b=2">Search</a>`

	got, err := Links(strings.NewReader(page))

	require.NoError(t, err)
	assert.Equal(t, []string{"/search?a=1&b=2"}, got.Hrefs)
}

// Given a self-closing link <a href="/x"/>
// When its links are extracted
// Then it is found
func TestLinksWhenAnchorIsSelfClosingShouldFindLink(t *testing.T) {
	page := `<a href="/x"/>`

	got, err := Links(strings.NewReader(page))

	require.NoError(t, err)
	assert.Equal(t, []string{"/x"}, got.Hrefs)
}

// Given malformed HTML with unclosed tags
// When its links are extracted
// Then the links are still found, as a browser would find them
func TestLinksWhenHTMLIsMalformedShouldStillFindLinks(t *testing.T) {
	page := `<html><body><div><a href="/one">One<p><a href="/two">Two`

	got, err := Links(strings.NewReader(page))

	require.NoError(t, err)
	assert.Equal(t, []string{"/one", "/two"}, got.Hrefs)
}

// Given the same link appearing twice on a page
// When its links are extracted
// Then both are returned (duplicates are kept; the visited set handles them later)
func TestLinksWhenLinkAppearsTwiceShouldKeepBoth(t *testing.T) {
	page := `<a href="/a">A</a><a href="/a">A again</a>`

	got, err := Links(strings.NewReader(page))

	require.NoError(t, err)
	assert.Equal(t, []string{"/a", "/a"}, got.Hrefs)
}

// Given hrefs on tags other than <a>, such as a stylesheet <link>
// When its links are extracted
// Then they are not returned, because only page links are followed
func TestLinksWhenHrefIsOnNonAnchorTagShouldIgnoreIt(t *testing.T) {
	page := `<head><link rel="stylesheet" href="/style.css"></head><body><a href="/page">Page</a></body>`

	got, err := Links(strings.NewReader(page))

	require.NoError(t, err)
	assert.Equal(t, []string{"/page"}, got.Hrefs)
}

// Given a page with a <base href> tag
// When its links are extracted
// Then the base href is returned so links can be resolved against it
func TestLinksWhenPageHasBaseTagShouldReturnBaseHref(t *testing.T) {
	page := `<head><base href="https://monzo.com/blog/"></head><body><a href="post-1">Post</a></body>`

	got, err := Links(strings.NewReader(page))

	require.NoError(t, err)
	assert.Equal(t, "https://monzo.com/blog/", got.BaseHref)
	assert.Equal(t, []string{"post-1"}, got.Hrefs)
}

// Given a page with two <base href> tags
// When its links are extracted
// Then only the first base href is returned, as browsers do
func TestLinksWhenPageHasTwoBaseTagsShouldReturnFirst(t *testing.T) {
	page := `<base href="https://monzo.com/first/"><base href="https://monzo.com/second/">`

	got, err := Links(strings.NewReader(page))

	require.NoError(t, err)
	assert.Equal(t, "https://monzo.com/first/", got.BaseHref)
}

// Given a <base> tag without an href, followed by one with an href
// When its links are extracted
// Then the first <base> that has an href is used, as browsers do
func TestLinksWhenFirstBaseTagHasNoHrefShouldUseNextBaseWithHref(t *testing.T) {
	page := `<base target="_blank"><base href="https://monzo.com/blog/">`

	got, err := Links(strings.NewReader(page))

	require.NoError(t, err)
	assert.Equal(t, "https://monzo.com/blog/", got.BaseHref)
}

// Given a <base> tag with no attributes at all
// When its links are extracted
// Then the base href stays empty
func TestLinksWhenBaseTagHasNoAttributesShouldReturnEmptyBaseHref(t *testing.T) {
	page := `<base><a href="/a">A</a>`

	got, err := Links(strings.NewReader(page))

	require.NoError(t, err)
	assert.Empty(t, got.BaseHref)
	assert.Equal(t, []string{"/a"}, got.Hrefs)
}

// Given a page with no <base> tag
// When its links are extracted
// Then the base href is empty
func TestLinksWhenPageHasNoBaseTagShouldReturnEmptyBaseHref(t *testing.T) {
	page := `<a href="/a">A</a>`

	got, err := Links(strings.NewReader(page))

	require.NoError(t, err)
	assert.Empty(t, got.BaseHref)
}

// Given a reader that fails, like a dropped connection
// When its links are extracted
// Then the read error is returned with an empty result, so the caller can retry
func TestLinksWhenReaderFailsShouldReturnErrorAndEmptyResult(t *testing.T) {
	readErr := errors.New("connection reset")

	got, err := Links(iotest.ErrReader(readErr))

	assert.ErrorIs(t, err, readErr)
	assert.Empty(t, got.Hrefs)
	assert.Empty(t, got.BaseHref)
}
