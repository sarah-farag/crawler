package extract

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Given a page with one link
// When its links are extracted
// Then that link's href is returned
func TestLinksWhenPageHasOneLinkShouldReturnIt(t *testing.T) {
	page := `<html><body><a href="post-1">First post</a></body></html>`

	got, err := Links(strings.NewReader(page))

	require.NoError(t, err)
	assert.Equal(t, []string{"post-1"}, got.Hrefs)
}
