package main

import (
	"context"
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"os"
	"os/signal"

	"github.com/sarah-farag/crawler/internal/config"
	"github.com/sarah-farag/crawler/internal/crawl"
	"github.com/sarah-farag/crawler/internal/fetch"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	err := run(ctx, os.Args[1:], os.Stdout, os.Stderr)
	if err != nil {
		stop()
		fmt.Fprintln(os.Stderr, "crawler: ", err)
		os.Exit(1)
	}

}

func run(ctx context.Context, args []string, stdout, stderr io.Writer) error {

	cfg := config.Default()
	if err := cfg.ParseFlags(args, stderr); err != nil {
		return err
	}
	// stop the crawl by itself after max-duration
	if cfg.MaxDuration > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, cfg.MaxDuration)
		defer cancel()
	}

	f := fetch.New(cfg.Timeout)

	// create the results file
	file, err := os.Create(cfg.Output)
	if err != nil {
		return fmt.Errorf("create output file: %w", err)
	}
	cw := csv.NewWriter(file)

	// the first row names the columns
	cw.Write([]string{"page", "link", "error"})
	// write one row per link, so the results can be filtered in a spreadsheet
	report := func(r crawl.Report) {
		// a failed page gets one row with its error
		if r.Err != nil {
			cw.Write([]string{r.URL, "", r.Err.Error()})
			return
		}
		// a page with no links still gets one row, so it is not lost
		if len(r.Links) == 0 {
			cw.Write([]string{r.URL, "", ""})
			return
		}
		for _, link := range r.Links {
			cw.Write([]string{r.URL, link, ""})
		}
	}
	crawlErr := crawl.Crawl(ctx, cfg.Seed, f, cfg.Workers, cfg.MaxPages, report)
	// reaching max-duration is a normal way to finish, not a failure
	if errors.Is(crawlErr, context.DeadlineExceeded) {
		fmt.Fprintf(stdout, "stopped after %s (max-duration)\n", cfg.MaxDuration)
		crawlErr = nil
	}

	// save the results even if the crawl stopped early
	cw.Flush()
	writeErr := cw.Error()
	closeErr := file.Close()

	if crawlErr == nil {
		fmt.Fprintf(stdout, "results written to %s\n", cfg.Output)
	}
	return errors.Join(crawlErr, writeErr, closeErr)
}
