// Package stats is a database client that publishes its counters with expvar.
package stats

import "expvar"

type Client struct{ requests, errors *expvar.Int }

// New publishes <name>_requests and <name>_errors in the process-wide expvar registry.
func New(name string) *Client {
	return &Client{requests: expvar.NewInt(name + "_requests"), errors: expvar.NewInt(name + "_errors")}
}

// Do simulates one request.
func (c *Client) Do(fail bool) {
	c.requests.Add(1)
	if fail {
		c.errors.Add(1)
	}
}
