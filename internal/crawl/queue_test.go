package crawl

import (
	"net/url"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Given a new, empty queue
// When its length is checked
// Then it is zero
func TestQueueWhenNewShouldBeEmpty(t *testing.T) {
	q := &queue{}

	assert.Equal(t, 0, q.len())
}

// Given an empty queue
// When an item is popped
// Then nothing is returned and ok is false
func TestQueuePopWhenEmptyShouldReturnFalse(t *testing.T) {
	q := &queue{}

	got, ok := q.pop()

	assert.False(t, ok)
	assert.Nil(t, got)
}

// Given a queue with one URL pushed
// When it is popped
// Then the same URL is returned and the queue is empty again
func TestQueuePopWhenOneItemShouldReturnItAndBecomeEmpty(t *testing.T) {
	q := &queue{}
	u := &url.URL{Scheme: "https", Host: "monzo.com", Path: "/a"}
	q.push(u)

	got, ok := q.pop()

	require.True(t, ok)
	assert.Same(t, u, got)
	assert.Equal(t, 0, q.len())
}

// Given three URLs pushed in order
// When they are popped
// Then they come out in the same order they went in (first in, first out)
func TestQueuePopWhenSeveralItemsShouldReturnThemInOrder(t *testing.T) {
	q := &queue{}
	a := &url.URL{Scheme: "https", Host: "monzo.com", Path: "/a"}
	b := &url.URL{Scheme: "https", Host: "monzo.com", Path: "/b"}
	c := &url.URL{Scheme: "https", Host: "monzo.com", Path: "/c"}
	q.push(a)
	q.push(b)
	q.push(c)

	first, _ := q.pop()
	second, _ := q.pop()
	third, _ := q.pop()

	assert.Same(t, a, first)
	assert.Same(t, b, second)
	assert.Same(t, c, third)
}

// Given a queue with items pushed and popped
// When its length is checked
// Then it counts only the items still waiting
func TestQueueLenWhenItemsPushedAndPoppedShouldCountWaitingItems(t *testing.T) {
	q := &queue{}
	q.push(&url.URL{Path: "/a"})
	q.push(&url.URL{Path: "/b"})
	q.push(&url.URL{Path: "/c"})
	q.pop()

	assert.Equal(t, 2, q.len())
}

// Given a queue that was emptied
// When a new URL is pushed
// Then it can be popped as normal
func TestQueuePushWhenQueueWasEmptiedShouldStillWork(t *testing.T) {
	q := &queue{}
	q.push(&url.URL{Path: "/a"})
	q.pop()
	u := &url.URL{Path: "/b"}

	q.push(u)
	got, ok := q.pop()

	require.True(t, ok)
	assert.Same(t, u, got)
}
