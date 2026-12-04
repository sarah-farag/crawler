// Package config holds the crawler's configs
package config

import (
	"errors"
	"fmt"
	"io"
	"net/url"
	"time"

	"github.com/spf13/pflag"
)

const (
	// DefaultTimeout is how long to wait for one page before giving up
	DefaultTimeout = 10 * time.Second
	// DefaultWorkers is how many pages are downloaded at the same time
	DefaultWorkers = 8
)

// Config defines the command line arguments for configuring the crawler
type Config struct {
	// Seed is the page the crawl starts from; only pages on its host are followed.
	Seed *url.URL
	// Timeout is how long to wait for one page before giving up
	Timeout time.Duration
	// Workers is how many pages are downloaded at the same time
	Workers int
}

// Default returns a Config with every setting at its default value
func Default() Config {
	return Config{
		Timeout: DefaultTimeout,
		Workers: DefaultWorkers,
	}
}

// ParseFlags reads settings from command-line arguments then validates it
func (c *Config) ParseFlags(args []string, output io.Writer) error {
	// return errors instead of exiting the program, so bad input can be tested
	fs := pflag.NewFlagSet("crawler", pflag.ContinueOnError)
	fs.SetOutput(output)

	// each flag has a long name (--workers) and a short one (-w)
	fs.IntVarP(&c.Workers, "workers", "w", c.Workers, "number of pages to download at the same time")
	fs.DurationVarP(&c.Timeout, "timeout", "t", c.Timeout, "how long to wait for one page, e.g. 5s or 500ms")
	if err := fs.Parse(args); err != nil {
		return err
	}

	// the seed URL is the one argument that is not a flag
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
	return nil
}
