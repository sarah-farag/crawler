// Package fetch handles the logic for downloading the pages and extracting their links
package fetch

import (
	"context"
	"errors"
	"fmt"
	"mime"
	"net/http"
	"net/url"
	"time"

	"github.com/sarah-farag/crawler/internal/extract"
)

// ErrUnexpectedStatus is returned when the server responds with a non-2xx status code
var ErrUnexpectedStatus = errors.New("unexpected status code")

// ErrNotHTML is returned when the fetched page is not a webpage (ie a pdf, image etc)
var ErrNotHTML = errors.New("not a web page")

// Fetcher downloads pages over HTTP
type Fetcher struct {
	client *http.Client
}

// Page is the result of fetching one URL
type Page struct {
	// StatusCode is the HTTP status returned by the server (ie 200 or 404)
	StatusCode int
	// Hrefs are the raw href values of every <a> tag on the page, in page order
	Hrefs []string
	// BaseHref is the th epage's first base href or empty if it has none
	BaseHref string
}

// New returns a Fetcher whose requests give up after a timeout
func New(timeout time.Duration) *Fetcher {
	return &Fetcher{
		client: &http.Client{Timeout: timeout},
	}
}

// Fetch downloads u and returns its extracted links
// returns ErrUnexpectedStatus for any non 2xx response
func (f *Fetcher) Fetch(ctx context.Context, u *url.URL) (Page, error) {
	// create a request with the context
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return Page{}, fmt.Errorf("create request for %s: %w", u, err)
	}

	resp, err := f.client.Do(req)

	if err != nil {
		return Page{}, fmt.Errorf("fetch %s: %w", u, err)
	}
	defer resp.Body.Close()

	// success is indicated with 2xx status codes:
	statusOK := resp.StatusCode >= 200 && resp.StatusCode < 300
	if !statusOK {
		return Page{StatusCode: resp.StatusCode},
			fmt.Errorf("fetch %s: %w: %d", u, ErrUnexpectedStatus, resp.StatusCode)
	}

	// check that the fetched page is a webpage
	contentType := resp.Header.Get("Content-Type")
	mediaType, _, err := mime.ParseMediaType(contentType)

	if err != nil || mediaType != "text/html" {
		return Page{StatusCode: resp.StatusCode},
			fmt.Errorf("fetch %s: %w (content type %q)", u, ErrNotHTML, contentType)
	}

	result, err := extract.Links(resp.Body)
	if err != nil {
		return Page{}, fmt.Errorf("extract links from %s: %w", u, err)
	}
	return Page{
		StatusCode: resp.StatusCode,
		Hrefs:      result.Hrefs,
		BaseHref:   result.BaseHref,
	}, nil

}
