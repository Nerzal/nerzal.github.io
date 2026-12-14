// Package db is version 1 of a database client. It is frozen and gets no more fixes.
package db

import (
	"io"
	"strings"
	"time"
)

const DefaultPort = 5432

type Row map[string]interface{}

// Client exposes its connection, so callers started using it directly.
type Client struct {
	Conn    io.ReadWriteCloser
	Addr    string
	Timeout time.Duration
}

// Open connects to addr. A timeoutSeconds of 0 means no timeout.
func Open(addr string, timeoutSeconds int) (*Client, error) {
	return &Client{Addr: addr, Timeout: time.Duration(timeoutSeconds) * time.Second}, nil
}

// Query returns the rows, or nil when something went wrong.
func (c *Client) Query(sql string) []Row { return nil }

// Quote escapes a string literal.
func Quote(s string) string { return "'" + strings.ReplaceAll(s, "'", "''") + "'" }
