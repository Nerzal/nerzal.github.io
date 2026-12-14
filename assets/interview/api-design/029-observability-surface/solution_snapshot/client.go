// Package stats is a database client that counts its work.
package stats

import "sync/atomic"

// Stats is a point-in-time copy of the counters. Fields may be added in minor releases,
// so compare single fields and do not compare whole values.
type Stats struct {
	Requests int64
	Errors   int64
	InFlight int64
}

type Client struct {
	requests, errors, inFlight atomic.Int64
}

func New() *Client { return &Client{} }

// Stats returns a consistent-enough copy. It never blocks requests.
func (c *Client) Stats() Stats {
	return Stats{Requests: c.requests.Load(), Errors: c.errors.Load(), InFlight: c.inFlight.Load()}
}

// Do simulates one request.
func (c *Client) Do(fail bool) {
	c.inFlight.Add(1)
	defer c.inFlight.Add(-1)
	c.requests.Add(1)
	if fail {
		c.errors.Add(1)
	}
}
