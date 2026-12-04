package crawl

import "net/url"

// queue is the crawler's to-do list of pages: first in, first out,
// so pages are visited in the order they were discovered
// It is not safe for use by several goroutines at once; only the crawl loop touches it
type queue struct {
	items []*url.URL
}

// push adds u to the back of the queue.
func (q *queue) push(u *url.URL) {
	q.items = append(q.items, u)
}

// pop removes and returns the URL at the front of the queue
// It returns false if the queue is empty
func (q *queue) pop() (*url.URL, bool) {
	if len(q.items) == 0 {
		return nil, false
	}
	u := q.items[0]
	q.items[0] = nil
	q.items = q.items[1:]
	return u, true
}

// len returns how many URLs are waiting in the queue
func (q *queue) len() int {
	return len(q.items)
}
