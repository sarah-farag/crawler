package config

import (
	"io"
	"net/url"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var monzo = &url.URL{Scheme: "https", Host: "monzo.com", Path: "/"}

// Given nothing configured
// When the default config is created
// Then it uses the default timeout and worker count, and has no seed
func TestDefaultWhenCalledShouldUseDefaultValues(t *testing.T) {
	got := Default()

	assert.Equal(t, DefaultTimeout, got.Timeout)
	assert.Equal(t, DefaultWorkers, got.Workers)
	assert.Nil(t, got.Seed)
}

// Given the default config with a valid seed
// When it is validated
// Then it is valid
func TestValidateWhenConfigHasSeedAndDefaultsShouldReturnNoError(t *testing.T) {
	c := Default()
	c.Seed = monzo

	err := c.Validate()

	assert.NoError(t, err)
}

// Given a config with no seed
// When it is validated
// Then an error is returned that names the problem
func TestValidateWhenSeedIsMissingShouldReturnError(t *testing.T) {
	c := Default()

	err := c.Validate()

	assert.ErrorContains(t, err, "seed")
}

// Given a seed with a scheme the crawler cannot use
// When it is validated
// Then an error is returned that says http or https is needed
func TestValidateWhenSeedSchemeIsNotHTTPShouldReturnError(t *testing.T) {
	c := Default()
	c.Seed = &url.URL{Scheme: "ftp", Host: "monzo.com"}

	err := c.Validate()

	assert.ErrorContains(t, err, "http")
}

// Given a seed with no host
// When it is validated
// Then an error is returned that names the problem
func TestValidateWhenSeedHasNoHostShouldReturnError(t *testing.T) {
	c := Default()
	c.Seed = &url.URL{Scheme: "https"}

	err := c.Validate()

	assert.ErrorContains(t, err, "host")
}

// Given a config with exactly one worker, the smallest allowed
// When it is validated
// Then it is valid
func TestValidateWhenWorkersIsOneShouldReturnNoError(t *testing.T) {
	c := Config{Seed: monzo, Timeout: time.Second, Workers: 1, Output: DefaultOutput}
	err := c.Validate()

	assert.NoError(t, err)
}

// Given a config with zero workers
// When it is validated
// Then an error is returned that names the problem
func TestValidateWhenWorkersIsZeroShouldReturnError(t *testing.T) {
	c := Config{Seed: monzo, Timeout: time.Second, Workers: 0}

	err := c.Validate()

	assert.ErrorContains(t, err, "workers")
}

// Given a config with a negative number of workers
// When it is validated
// Then an error is returned that names the problem
func TestValidateWhenWorkersIsNegativeShouldReturnError(t *testing.T) {
	c := Config{Seed: monzo, Timeout: time.Second, Workers: -3}

	err := c.Validate()

	assert.ErrorContains(t, err, "workers")
}

// Given a config with a zero timeout
// When it is validated
// Then an error is returned that names the problem
func TestValidateWhenTimeoutIsZeroShouldReturnError(t *testing.T) {
	c := Config{Seed: monzo, Timeout: 0, Workers: 1}

	err := c.Validate()

	assert.ErrorContains(t, err, "timeout")
}

// Given a config with a negative timeout
// When it is validated
// Then an error is returned that names the problem
func TestValidateWhenTimeoutIsNegativeShouldReturnError(t *testing.T) {
	c := Config{Seed: monzo, Timeout: -time.Second, Workers: 1}

	err := c.Validate()

	assert.ErrorContains(t, err, "timeout")
}

// Given only a seed URL on the command line
// When the flags are parsed
// Then the seed is set and the other settings keep their defaults
func TestParseFlagsWhenOnlySeedIsGivenShouldUseDefaults(t *testing.T) {
	c := Default()

	err := c.ParseFlags([]string{"https://monzo.com/"}, io.Discard)

	require.NoError(t, err)
	assert.Equal(t, "https://monzo.com/", c.Seed.String())
	assert.Equal(t, DefaultWorkers, c.Workers)
	assert.Equal(t, DefaultTimeout, c.Timeout)
}

// Given long flags "--workers 4 --timeout 5s" followed by a seed URL
// When the flags are parsed
// Then every setting is taken from the command line
func TestParseFlagsWhenLongFlagsAreGivenShouldUseThem(t *testing.T) {
	c := Default()

	err := c.ParseFlags([]string{"--workers", "4", "--timeout", "5s", "https://monzo.com/"}, io.Discard)

	require.NoError(t, err)
	assert.Equal(t, 4, c.Workers)
	assert.Equal(t, 5*time.Second, c.Timeout)
	assert.Equal(t, "https://monzo.com/", c.Seed.String())
}

// Given short flags "-w 4 -t 5s" followed by a seed URL
// When the flags are parsed
// Then the short forms work the same as the long ones
func TestParseFlagsWhenShortFlagsAreGivenShouldUseThem(t *testing.T) {
	c := Default()

	err := c.ParseFlags([]string{"-workers", "4", "-timeout", "5s", "https://monzo.com/"}, io.Discard)

	require.NoError(t, err)
	assert.Equal(t, 4, c.Workers)
	assert.Equal(t, 5*time.Second, c.Timeout)
}

// Given a flag placed after the seed URL
// When the flags are parsed
// Then an error is returned, because flags must come before the URL
func TestParseFlagsWhenFlagComesAfterSeedShouldReturnError(t *testing.T) {
	c := Default()

	err := c.ParseFlags([]string{"https://monzo.com/", "-workers", "4"}, io.Discard)

	assert.ErrorContains(t, err, "exactly one")
}

// Given no seed URL on the command line
// When the flags are parsed
// Then an error is returned explaining that one is expected
func TestParseFlagsWhenSeedIsMissingShouldReturnError(t *testing.T) {
	c := Default()

	err := c.ParseFlags([]string{"--workers", "4"}, io.Discard)

	assert.ErrorContains(t, err, "seed URL")
}

// Given two URLs on the command line
// When the flags are parsed
// Then an error is returned, because the crawler takes exactly one seed
func TestParseFlagsWhenTwoSeedsAreGivenShouldReturnError(t *testing.T) {
	c := Default()

	err := c.ParseFlags([]string{"https://monzo.com/", "https://example.com/"}, io.Discard)

	assert.ErrorContains(t, err, "exactly one")
}

// Given a seed URL that cannot be parsed
// When the flags are parsed
// Then an error is returned that names the seed
func TestParseFlagsWhenSeedIsMalformedShouldReturnError(t *testing.T) {
	c := Default()

	err := c.ParseFlags([]string{"%zz"}, io.Discard)

	assert.ErrorContains(t, err, "invalid seed URL")
}

// Given a seed written without http:// or https://, such as "monzo.com"
// When the flags are parsed
// Then an error is returned that tells the user what to type
func TestParseFlagsWhenSeedHasNoSchemeShouldReturnError(t *testing.T) {
	c := Default()

	err := c.ParseFlags([]string{"monzo.com"}, io.Discard)

	assert.ErrorContains(t, err, "http")
}

// Given a worker count that is not a number
// When the flags are parsed
// Then an error is returned
func TestParseFlagsWhenWorkersIsNotANumberShouldReturnError(t *testing.T) {
	c := Default()

	err := c.ParseFlags([]string{"--workers", "abc", "https://monzo.com/"}, io.Discard)

	assert.Error(t, err)
}

// Given "--workers 0", which parses but makes no sense
// When the flags are parsed
// Then the validation error is returned
func TestParseFlagsWhenWorkersIsZeroShouldReturnValidationError(t *testing.T) {
	c := Default()

	err := c.ParseFlags([]string{"--workers", "0", "https://monzo.com/"}, io.Discard)

	assert.ErrorContains(t, err, "workers")
}

// Given a flag the crawler does not know
// When the flags are parsed
// Then an error is returned
func TestParseFlagsWhenFlagIsUnknownShouldReturnError(t *testing.T) {
	c := Default()

	err := c.ParseFlags([]string{"--speed", "fast", "https://monzo.com/"}, io.Discard)

	assert.Error(t, err)
}

// Given "-max-pages 100 -max-duration 2m" and a seed URL
// When the flags are parsed
// Then both limits are set
func TestParseFlagsWhenLimitsAreGivenShouldUseThem(t *testing.T) {
	c := Default()

	err := c.ParseFlags([]string{"-max-pages", "100", "-max-duration", "2m", "https://monzo.com/"}, io.Discard)

	require.NoError(t, err)
	assert.Equal(t, 100, c.MaxPages)
	assert.Equal(t, 2*time.Minute, c.MaxDuration)
}

// Given no limits on the command line
// When the flags are parsed
// Then both limits are 0, meaning no limit
func TestParseFlagsWhenNoLimitsAreGivenShouldHaveNoLimits(t *testing.T) {
	c := Default()

	err := c.ParseFlags([]string{"https://monzo.com/"}, io.Discard)

	require.NoError(t, err)
	assert.Equal(t, 0, c.MaxPages)
	assert.Equal(t, time.Duration(0), c.MaxDuration)
}

// Given a negative page limit
// When it is validated
// Then an error is returned that names the problem
func TestValidateWhenMaxPagesIsNegativeShouldReturnError(t *testing.T) {
	c := Config{Seed: monzo, Timeout: time.Second, Workers: 1, Output: DefaultOutput, MaxPages: -1}

	err := c.Validate()

	assert.ErrorContains(t, err, "max-pages")
}

// Given a negative time limit
// When it is validated
// Then an error is returned that names the problem
func TestValidateWhenMaxDurationIsNegativeShouldReturnError(t *testing.T) {
	c := Config{Seed: monzo, Timeout: time.Second, Workers: 1, Output: DefaultOutput, MaxDuration: -time.Second}

	err := c.Validate()

	assert.ErrorContains(t, err, "max-duration")
}
