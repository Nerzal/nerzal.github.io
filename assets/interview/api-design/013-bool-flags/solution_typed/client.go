// Package db is a small database client.
package db

import "fmt"

// Client talks to one database server.
type Client struct{}

// New returns a client.
func New() *Client { return &Client{} }

// Async says whether Query returns before the server confirms.
type Async bool

// Retry says whether Query runs once more after an error.
type Retry bool

const (
	Synchronous  Async = false
	Asynchronous Async = true
	NoRetry      Retry = false
	Retrying     Retry = true
)

// Query runs sql. Call it as c.Query(sql, db.Asynchronous, db.NoRetry).
func (c *Client) Query(sql string, async Async, retry Retry) string {
	return fmt.Sprintf("%s async=%t retry=%t", sql, bool(async), bool(retry))
}
