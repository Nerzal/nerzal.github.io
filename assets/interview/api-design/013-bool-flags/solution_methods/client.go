// Package db is a small database client.
package db

import "fmt"

// Client talks to one database server.
type Client struct{}

// New returns a client.
func New() *Client { return &Client{} }

// Query runs sql. With async it returns before the server confirms, with retry it runs once more after an error.
func (c *Client) Query(sql string, async bool, retry bool) string {
	return fmt.Sprintf("%s async=%t retry=%t", sql, async, retry)
}

// QueryAsync runs sql and returns before the server confirms.
func (c *Client) QueryAsync(sql string) string { return c.Query(sql, true, false) }

// QueryWithRetry runs sql and runs it once more after an error.
func (c *Client) QueryWithRetry(sql string) string { return c.Query(sql, false, true) }
