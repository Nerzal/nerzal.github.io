// Package db is a small database client.
package db

import (
	"context"
	"errors"
	"log/slog"
)

var (
	ErrEmpty = errors.New("db: empty query")
	errFlaky = errors.New("db: connection reset")
)

// Client logs only to the logger it is given. Without [WithLogger] it logs nothing.
type Client struct{ logger *slog.Logger }

// Option changes one setting of a new [Client].
type Option func(*Client)

// WithLogger sends diagnostics to logger. Queries are logged at Debug, retries at Warn.
// Errors are returned, never logged: the caller decides what to do with them.
func WithLogger(logger *slog.Logger) Option { return func(c *Client) { c.logger = logger } }

func New(options ...Option) *Client {
	client := &Client{logger: slog.New(slog.DiscardHandler)}
	for _, option := range options {
		option(client)
	}
	return client
}

// Query runs sql and retries once after a connection reset.
func (c *Client) Query(sql string) error {
	ctx := context.Background()
	c.logger.LogAttrs(ctx, slog.LevelDebug, "query", slog.Int("bytes", len(sql)))
	if sql == "" {
		return ErrEmpty
	}
	if err := attempt(sql, 0); err != nil {
		c.logger.LogAttrs(ctx, slog.LevelWarn, "retrying", slog.String("cause", err.Error()))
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
