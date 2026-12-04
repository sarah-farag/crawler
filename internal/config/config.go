// Package config holds the crawler's configs
package config

import (
	"flag"
	"fmt"
	"io"
	"time"
)

const (
	// DefaultTimeout is how long to wait for one page before giving up
	DefaultTimeout = 10 * time.Second
	// DefaultWorkers is how many pages are downloaded at the same time
	DefaultWorkers = 8
)

// Config defines the command line arguments for configuring the crawler
type Config struct {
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
	fs := flag.NewFlagSet("crawler", flag.ContinueOnError)
	fs.SetOutput(output)

	fs.IntVar(&c.Workers, "workers", c.Workers, "number of pages to download at the same time")
	fs.DurationVar(&c.Timeout, "timeout", c.Timeout, "how long to wait for one page, e.g. 5s or 500ms")

	if err := fs.Parse(args); err != nil {
		return err
	}
	return c.Validate()
}

// Validate reports whether c can be used for a crawl
func (c Config) Validate() error {
	if c.Workers < 1 {
		return fmt.Errorf("workers must be at least 1, got %d", c.Workers)
	}
	if c.Timeout <= 0 {
		return fmt.Errorf("timeout must be greater than 0, got %s", c.Timeout)
	}
	return nil
}
