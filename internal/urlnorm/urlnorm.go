// package urlnorm is for normalising the urls that the crawler finds on a page
package urlnorm

import (
	"fmt"
	"net/url"
	"strings"
)

// ResolveURL takes the url of the page the crawler is in and a raw href from its HTML and resolve's the href into
// its full address or returns an error if the href is malformed
func ResolveURL(baseURL *url.URL, href string) (resolvedURL *url.URL, err error) {
	//pare the ref into a url structure
	ref, err := url.Parse(href)

	if err != nil {
		return nil, fmt.Errorf("There was an error paresing the ref %q: %w", ref, err)
	}

	resolvedRef := baseURL.ResolveReference(ref)

	return resolvedRef, nil
}

// Normalise returns the canonical form of u, used as the visited-set key so different spellings of the same page match
// 1- lower casing the url's schema and host ("MONZO.com is the same as monzo.com")
// 2- Keep the path's case (/career and /Career can be different pages)
// 3- Remove a fragment (fragmenets are not a new page but rather a refrence to a place inside the same page)
// 4- Drop the default port (:443 and :80)
func Normalise(u *url.URL) string {
	//copy the url so that we do not modify the caller's url
	uCopy := *u

	//lower-case the schema and host
	uCopy.Host = strings.ToLower(uCopy.Host)
	uCopy.Scheme = strings.ToLower(uCopy.Scheme)

	// trim the default port from the host
	switch uCopy.Scheme {
	case "https":
		uCopy.Host = strings.TrimSuffix(uCopy.Host, ":443") //for https
	case "http":
		uCopy.Host = strings.TrimSuffix(uCopy.Host, ":80") //for http

	}

	uCopy.Fragment = ""
	uCopy.RawFragment = ""

	if uCopy.Path == "" {
		uCopy.Path = "/"
	}

	return uCopy.String()

}

// IsSameHost takes the seed host of the site we want to crawl then reports
// whether u is on the seed host, ignoring letter case, port and scheme
func IsSameHost(seedHost string, u *url.URL) bool {
	return strings.EqualFold(u.Hostname(), seedHost)
}

// IsCrawlable decides if the resolved url u is a link that can be crawled
func IsCrawlable(u *url.URL) bool {
	if u.Host == "" {
		return false
	}
	return strings.EqualFold(u.Scheme, "http") || strings.EqualFold(u.Scheme, "https")
}
