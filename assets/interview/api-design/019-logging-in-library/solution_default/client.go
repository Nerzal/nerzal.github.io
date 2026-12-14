// Package db is a small database client.
package db

import (
	"errors"
	"log/slog"
)

var (
	ErrEmpty = errors.New("db: empty query")
	errFlaky = errors.New("db: connection reset")
)

type Client struct{}

func New() *Client { return &Client{} }

// Query runs sql and retries once after a connection reset.
func (c *Client) Query(sql string) error {
	slog.Debug("db: query", "bytes", len(sql))
	if sql == "" {
		return ErrEmpty
	}
	if err := attempt(sql, 0); err != nil {
		slog.Warn("db: retrying", "cause", err)
		return attempt(sql, 1)
	}
	return nil
}

// attempt simulates a server that resets the first connection for the statement "flaky".
func attempt(sql string, number int) error {
	if sql == "flaky" && number == 0 {
		return errFlaky
	}
	return nil
}
