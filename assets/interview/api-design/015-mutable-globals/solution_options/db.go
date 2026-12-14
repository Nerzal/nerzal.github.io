// Package db is a small database client.
package db

import (
	"fmt"
	"time"
)

// DefaultTimeout is the timeout of a client created without [WithTimeout].
const DefaultTimeout = 5 * time.Second

// Client holds its own settings. Two clients never influence each other.
type Client struct{ timeout time.Duration }

// Option changes one setting of a new [Client].
type Option func(*Client)

// WithTimeout sets the timeout of one client.
func WithTimeout(timeout time.Duration) Option { return func(c *Client) { c.timeout = timeout } }

// NewClient returns a client with [DefaultTimeout], changed by options.
func NewClient(options ...Option) *Client {
	client := &Client{timeout: DefaultTimeout}
	for _, option := range options {
		option(client)
	}
	return client
}

// Timeout returns the timeout of this client.
func (c *Client) Timeout() time.Duration { return c.timeout }

var defaultClient = NewClient()

// Query runs sql on a shared client with default settings.
func Query(sql string) string { return fmt.Sprintf("%s (timeout %s)", sql, defaultClient.Timeout()) }
