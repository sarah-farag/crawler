// Package config holds the crawler's configs
package config

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"net/url"
	"time"
)

const (
	// DefaultTimeout is how long to wait for one page before giving up
	DefaultTimeout = 10 * time.Second
	// DefaultWorkers is how many pages are downloaded at the same time
	DefaultWorkers = 8
	// DefaultOutput is the CSV file the results are written to
	DefaultOutput = "results.csv"
)

// Config defines the command line arguments for configuring the crawler
type Config struct {
	// Seed is the page the crawl starts from; only pages on its host are followed.
	Seed *url.URL
	// Timeout is how long to wait for one page before giving up
	Timeout time.Duration
	// Workers is how many pages are downloaded at the same time
	Workers int
	// Output is the path of the CSV file the results are written to
	Output string
	// MaxPages is the maximum number of pages to visit
	MaxPages int
	// MaxDuration is the maximum duration for the crawler to run
	MaxDuration time.Duration
}

// Default returns a Config with every setting at its default value
func Default() Config {
	return Config{
		Timeout: DefaultTimeout,
		Workers: DefaultWorkers,
		Output:  DefaultOutput,
	}
}

// ParseFlags reads settings from command-line arguments then validates it.
// Flags must come before the seed URL, e.g. crawler -workers 4 https://monzo.com/
func (c *Config) ParseFlags(args []string, output io.Writer) error {
	// return errors instead of exiting the program, so bad input can be tested
	fs := flag.NewFlagSet("crawler", flag.ContinueOnError)
	fs.SetOutput(output)

	fs.IntVar(&c.Workers, "workers", c.Workers, "number of pages to download at the same time")
	fs.DurationVar(&c.Timeout, "timeout", c.Timeout, "how long to wait for one page, e.g. 5s or 500ms")
	fs.StringVar(&c.Output, "output", c.Output, "CSV file to write the results to")
	fs.IntVar(&c.MaxPages, "max-pages", c.MaxPages, "stop after visiting this many pages (0 means no limit)")
	fs.DurationVar(&c.MaxDuration, "max-duration", c.MaxDuration, "stop after this long, e.g. 2m (0 means no limit)")
	if err := fs.Parse(args); err != nil {
		return err
	}

	// the seed URL is the one argument left after the flags
	if fs.NArg() != 1 {
		return errors.New("expected exactly one seed URL, e.g. crawler https://monzo.com/")
	}
	seed, err := url.Parse(fs.Arg(0))
	if err != nil {
		return fmt.Errorf("invalid seed URL: %w", err)
	}
	c.Seed = seed

	return c.Validate()
}

// Validate reports whether c can be used for a crawl
func (c Config) Validate() error {
	// the crawl needs a web address to start from
	if c.Seed == nil {
		return errors.New("seed URL is required")
	}
	if c.Seed.Scheme != "http" && c.Seed.Scheme != "https" {
		return fmt.Errorf("seed URL must start with http:// or https://, got %q", c.Seed)
	}
	if c.Seed.Host == "" {
		return fmt.Errorf("seed URL must include a host, got %q", c.Seed)
	}
	if c.Workers < 1 {
		return fmt.Errorf("workers must be at least 1, got %d", c.Workers)
	}
	if c.Timeout <= 0 {
		return fmt.Errorf("timeout must be greater than 0, got %s", c.Timeout)
	}
	if c.Output == "" {
		return errors.New("output file is required")
	}
	if c.MaxPages < 0 {
		return fmt.Errorf("max-pages cannot be negative, got %d", c.MaxPages)
	}
	if c.MaxDuration < 0 {
		return fmt.Errorf("max-duration cannot be negative, got %s", c.MaxDuration)
	}
	return nil
}
