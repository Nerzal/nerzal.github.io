// Package db is a small database client.
package db

import (
	"errors"
	"fmt"
)

var (
	ErrEmpty = errors.New("db: empty query")
	errFlaky = errors.New("db: connection reset")
)

type Client struct{}

func New() *Client { return &Client{} }

// Query runs sql and retries once after a connection reset.
func (c *Client) Query(sql string) error {
	if sql == "" {
		return ErrEmpty
	}
	if err := attempt(sql, 0); err != nil {
		if retryErr := attempt(sql, 1); retryErr != nil {
			return fmt.Errorf("db: retry failed after %w: %w", err, retryErr)
		}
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
