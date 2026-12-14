// Package db is a small database client.
package db

import "time"

const MAX_RETRIES = 3

// Client talks to one database server.
type Client struct {
	url     string
	timeout time.Duration
}

func DBNewClient(url string) *Client {
	return &Client{url: url, timeout: 5 * time.Second}
}

func (c *Client) GetUrl() string { return c.url }

func (c *Client) GetTimeout() time.Duration { return c.timeout }

func (c *Client) SetTimeout(timeout time.Duration) { c.timeout = timeout }
