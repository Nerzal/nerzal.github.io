// Package db is version 1.9 of a database client.
package db

import (
	"context"
	"strings"
	"time"
)

const DefaultPort = 5432

type Row map[string]any

type Client struct {
	addr    string
	timeout time.Duration
}

type Option func(*Client)

func WithTimeout(timeout time.Duration) Option { return func(c *Client) { c.timeout = timeout } }

// Open connects to addr.
func Open(ctx context.Context, addr string, options ...Option) (*Client, error) {
	c := &Client{addr: addr}
	for _, option := range options {
		option(c)
	}
	return c, nil
}

func (c *Client) Query(ctx context.Context, sql string) ([]Row, error) { return nil, nil }

// Quote escapes a string literal.
func Quote(s string) string { return "'" + strings.ReplaceAll(s, "'", "''") + "'" }
