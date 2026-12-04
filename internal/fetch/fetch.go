// Package fetch handles the logic for downloading the pages and extracting their links
package fetch

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"time"

	"github.com/sarah-farag/crawler/internal/extract"
)

type Fetcher struct {
	client *http.Client
}
type Page struct {
	StatusCode int
	Hrefs      []string
	BaseHref   string
}

func New(timeout time.Duration) *Fetcher {
	return &Fetcher{
		client: &http.Client{Timeout: timeout},
	}
}

func (f *Fetcher) Fetch(ctx context.Context, u *url.URL) (Page, error) {

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return Page{}, fmt.Errorf("An error occured when creating the request :%w", err)
	}

	resp, err := f.client.Do(req)

	if err != nil {
		return Page{}, fmt.Errorf("An error occured when sending the request %q : %w ", req, err)
	}
	defer resp.Body.Close()

	result, err := extract.Links(resp.Body)
	return Page{
		StatusCode: resp.StatusCode,
		Hrefs:      result.Hrefs,
		BaseHref:   result.BaseHref,
	}, nil

}
