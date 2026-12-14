// Package db is a small database client. Import it as example.com/db/v2.
package db

import "time"

const MaxRetries = 3

// Client talks to one database server.
type Client struct {
	url     string
	timeout time.Duration
}

// NewClient returns a client for the server at url.
func NewClient(url string) *Client {
	return &Client{url: url, timeout: 5 * time.Second}
}

// URL returns the server address.
func (c *Client) URL() string { return c.url }

// Timeout returns the per-request timeout.
func (c *Client) Timeout() time.Duration { return c.timeout }

func (c *Client) SetTimeout(timeout time.Duration) { c.timeout = timeout }
