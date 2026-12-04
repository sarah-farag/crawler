package config

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

// Given nothing configured
// When the default config is created
// Then it uses the default timeout and worker count
func TestDefaultWhenCalledShouldUseDefaultValues(t *testing.T) {
	got := Default()

	assert.Equal(t, DefaultTimeout, got.Timeout)
	assert.Equal(t, DefaultWorkers, got.Workers)
}

// Given the default config
// When it is validated
// Then it is valid
func TestValidateWhenConfigIsDefaultShouldReturnNoError(t *testing.T) {
	err := Default().Validate()

	assert.NoError(t, err)
}

// Given a config with exactly one worker, the smallest allowed
// When it is validated
// Then it is valid
func TestValidateWhenWorkersIsOneShouldReturnNoError(t *testing.T) {
	c := Config{Timeout: time.Second, Workers: 1}

	err := c.Validate()

	assert.NoError(t, err)
}

// Given a config with zero workers
// When it is validated
// Then an error is returned that names the problem
func TestValidateWhenWorkersIsZeroShouldReturnError(t *testing.T) {
	c := Config{Timeout: time.Second, Workers: 0}

	err := c.Validate()

	assert.ErrorContains(t, err, "workers")
}

// Given a config with a negative number of workers
// When it is validated
// Then an error is returned that names the problem
func TestValidateWhenWorkersIsNegativeShouldReturnError(t *testing.T) {
	c := Config{Timeout: time.Second, Workers: -3}

	err := c.Validate()

	assert.ErrorContains(t, err, "workers")
}

// Given a config with a zero timeout
// When it is validated
// Then an error is returned that names the problem
func TestValidateWhenTimeoutIsZeroShouldReturnError(t *testing.T) {
	c := Config{Timeout: 0, Workers: 1}

	err := c.Validate()

	assert.ErrorContains(t, err, "timeout")
}

// Given a config with a negative timeout
// When it is validated
// Then an error is returned that names the problem
func TestValidateWhenTimeoutIsNegativeShouldReturnError(t *testing.T) {
	c := Config{Timeout: -time.Second, Workers: 1}

	err := c.Validate()

	assert.ErrorContains(t, err, "timeout")
}
