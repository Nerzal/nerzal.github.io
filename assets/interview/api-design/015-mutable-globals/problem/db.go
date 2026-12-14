// Package db is a small database client.
package db

import (
	"fmt"
	"time"
)

var DefaultTimeout = 5 * time.Second

var Default = NewClient()

type Client struct{ timeout time.Duration }

func NewClient() *Client { return &Client{timeout: DefaultTimeout} }

func (c *Client) Timeout() time.Duration { return c.timeout }

func Query(sql string) string { return fmt.Sprintf("%s (timeout %s)", sql, Default.Timeout()) }
