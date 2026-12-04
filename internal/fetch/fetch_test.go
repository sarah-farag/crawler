package fetch

import (
	"context"
	"errors"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Given a server that returns an HTML page with links and a <base> tag
// When the page is fetched
// Then the status code, hrefs and base href are returned with no error
func TestFetchWhenPageIsHTMLShouldReturnLinks(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Write([]byte(`<base href="https://monzo.com/blog/"><a href="/a">A</a><a href="b">B</a>`))
	}))
	t.Cleanup(srv.Close)
	u, err := url.Parse(srv.URL)
	require.NoError(t, err)

	got, err := New(time.Second).Fetch(context.Background(), u)

	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, got.StatusCode)
	assert.Equal(t, []string{"/a", "b"}, got.Hrefs)
	assert.Equal(t, "https://monzo.com/blog/", got.BaseHref)
}

// Given a server that labels its HTML as "Text/HTML; charset=UTF-8"
// When the page is fetched
// Then it is accepted, because content types are case-insensitive and may carry extras
func TestFetchWhenContentTypeHasUpperCaseAndCharsetShouldStillAcceptHTML(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "Text/HTML; charset=UTF-8")
		w.Write([]byte(`<a href="/a">A</a>`))
	}))
	t.Cleanup(srv.Close)
	u, err := url.Parse(srv.URL)
	require.NoError(t, err)

	got, err := New(time.Second).Fetch(context.Background(), u)

	require.NoError(t, err)
	assert.Equal(t, []string{"/a"}, got.Hrefs)
}

// Given a server that answers 404 Not Found
// When the page is fetched
// Then ErrUnexpectedStatus is returned with the status code and no links
func TestFetchWhenStatusIs404ShouldReturnUnexpectedStatusError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		w.WriteHeader(http.StatusNotFound)
		w.Write([]byte(`<a href="/should-not-be-read">x</a>`))
	}))
	t.Cleanup(srv.Close)
	u, err := url.Parse(srv.URL)
	require.NoError(t, err)

	got, err := New(time.Second).Fetch(context.Background(), u)

	assert.ErrorIs(t, err, ErrUnexpectedStatus)
	assert.Equal(t, http.StatusNotFound, got.StatusCode)
	assert.Empty(t, got.Hrefs)
}

// Given a server that answers 503 Service Unavailable
// When the page is fetched
// Then ErrUnexpectedStatus is returned with the status code, so the caller can decide to retry
func TestFetchWhenStatusIs503ShouldReturnUnexpectedStatusErrorWithCode(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusServiceUnavailable)
	}))
	t.Cleanup(srv.Close)
	u, err := url.Parse(srv.URL)
	require.NoError(t, err)

	got, err := New(time.Second).Fetch(context.Background(), u)

	assert.ErrorIs(t, err, ErrUnexpectedStatus)
	assert.Equal(t, http.StatusServiceUnavailable, got.StatusCode)
}

// Given a server that returns a PDF
// When the page is fetched
// Then ErrNotHTML is returned and the body is not parsed
func TestFetchWhenContentIsPDFShouldReturnNotHTMLError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/pdf")
		w.Write([]byte("%PDF-1.7 not really a pdf"))
	}))
	t.Cleanup(srv.Close)
	u, err := url.Parse(srv.URL)
	require.NoError(t, err)

	got, err := New(time.Second).Fetch(context.Background(), u)

	assert.ErrorIs(t, err, ErrNotHTML)
	assert.Equal(t, http.StatusOK, got.StatusCode)
	assert.Empty(t, got.Hrefs)
}

// Given a server that sends no Content-Type header at all
// When the page is fetched
// Then ErrNotHTML is returned, because we cannot tell it is a web page
func TestFetchWhenContentTypeIsMissingShouldReturnNotHTMLError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// setting the header to nil stops Go's server from guessing a content type
		w.Header()["Content-Type"] = nil
		w.Write([]byte(`<a href="/a">A</a>`))
	}))
	t.Cleanup(srv.Close)
	u, err := url.Parse(srv.URL)
	require.NoError(t, err)

	_, err = New(time.Second).Fetch(context.Background(), u)

	assert.ErrorIs(t, err, ErrNotHTML)
}

// Given a server that is slower than the fetcher's timeout
// When the page is fetched
// Then a timeout error is returned instead of waiting forever
func TestFetchWhenServerIsSlowerThanTimeoutShouldReturnTimeoutError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// wait longer than the timeout, but stop early if the client gives up
		select {
		case <-time.After(time.Second):
		case <-r.Context().Done():
		}
	}))
	t.Cleanup(srv.Close)
	u, err := url.Parse(srv.URL)
	require.NoError(t, err)

	_, err = New(50*time.Millisecond).Fetch(context.Background(), u)

	require.Error(t, err)
	var netErr net.Error
	require.True(t, errors.As(err, &netErr), "expected a network error, got: %v", err)
	assert.True(t, netErr.Timeout(), "expected a timeout, got: %v", err)
}

// Given a context that has already been cancelled, as after Ctrl-C
// When the page is fetched
// Then a cancellation error is returned and no page is downloaded
func TestFetchWhenContextIsCancelledShouldReturnCancelledError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		w.Write([]byte(`<a href="/a">A</a>`))
	}))
	t.Cleanup(srv.Close)
	u, err := url.Parse(srv.URL)
	require.NoError(t, err)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err = New(time.Second).Fetch(ctx, u)

	assert.ErrorIs(t, err, context.Canceled)
}

// Given a server that has been shut down
// When the page is fetched
// Then a connection error is returned
func TestFetchWhenServerIsUnreachableShouldReturnError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
	u, err := url.Parse(srv.URL)
	require.NoError(t, err)
	srv.Close()

	_, err = New(time.Second).Fetch(context.Background(), u)

	assert.Error(t, err)
}

// Given a server that promises a longer body than it sends, like a dropped connection
// When the page is fetched
// Then the read error is returned with no links, so the caller can retry
func TestFetchWhenBodyIsCutOffShouldReturnExtractError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		w.Header().Set("Content-Length", "1000")
		w.Write([]byte(`<a href="/a">A</a>`))
	}))
	t.Cleanup(srv.Close)
	u, err := url.Parse(srv.URL)
	require.NoError(t, err)

	got, err := New(time.Second).Fetch(context.Background(), u)

	assert.ErrorContains(t, err, "extract links")
	assert.Empty(t, got.Hrefs)
}
