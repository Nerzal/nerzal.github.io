// Package db is a small database client.
package db

import (
	"fmt"
	"time"
)

// DefaultTimeout is read when a [Client] is created. Set it once at program start, before any
// client exists, and never again.
var DefaultTimeout = 5 * time.Second

type Client struct{ timeout time.Duration }

func NewClient() *Client { return &Client{timeout: DefaultTimeout} }

func (c *Client) Timeout() time.Duration { return c.timeout }

var defaultClient = NewClient()

func Query(sql string) string { return fmt.Sprintf("%s (timeout %s)", sql, defaultClient.Timeout()) }
