// Package db is a small database client.
package db

import "time"

const MaxRetries = 3

// Deprecated: use [MaxRetries].
const MAX_RETRIES = MaxRetries

// Client talks to one database server.
type Client struct {
	url     string
	timeout time.Duration
}

// NewClient returns a client for the server at url.
func NewClient(url string) *Client {
	return &Client{url: url, timeout: 5 * time.Second}
}

// Deprecated: use [NewClient].
func DBNewClient(url string) *Client { return NewClient(url) }

// URL returns the server address.
func (c *Client) URL() string { return c.url }

// Deprecated: use [Client.URL].
func (c *Client) GetUrl() string { return c.URL() }

// Timeout returns the per-request timeout.
func (c *Client) Timeout() time.Duration { return c.timeout }

// Deprecated: use [Client.Timeout].
func (c *Client) GetTimeout() time.Duration { return c.Timeout() }

func (c *Client) SetTimeout(timeout time.Duration) { c.timeout = timeout }
