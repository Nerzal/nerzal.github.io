// Package db is a database client.
package db

import (
	"context"
	"errors"
	"fmt"
	"time"
)

var ErrEmptyQuery = errors.New("db: empty SQL text: pass the statement as the second argument, for example Query(ctx, \"SELECT 1\")")

type Client struct{}

func New() *Client { return &Client{} }

// Result is what Query returns.
type Result struct{ Rows int }

type settings struct {
	timeout time.Duration
	retries int
	err     error
}

// Option changes how one call runs.
type Option func(*settings)

// WithTimeout limits how long one call may take. Pass a duration with a unit, for example 5 * time.Second.
func WithTimeout(timeout time.Duration) Option {
	return func(s *settings) {
		if timeout < time.Millisecond {
			s.err = fmt.Errorf("db: WithTimeout(%v) is shorter than 1ms, which usually means a missing unit: write WithTimeout(5 * time.Second)", timeout)
			return
		}
		s.timeout = timeout
	}
}

// WithRetries sets how often a failed call is repeated. Use WithRetries(0) to turn retries off.
func WithRetries(retries int) Option {
	return func(s *settings) {
		if retries < 0 {
			s.err = fmt.Errorf("db: WithRetries(%d): the count must be 0 or more; use WithRetries(0) to turn retries off", retries)
			return
		}
		s.retries = retries
	}
}

// Query runs sql.
func (c *Client) Query(ctx context.Context, sql string, options ...Option) (Result, error) {
	if sql == "" {
		return Result{}, ErrEmptyQuery
	}
	var applied settings
	for _, option := range options {
		option(&applied)
	}
	if applied.err != nil {
		return Result{}, applied.err
	}
	return Result{Rows: 1}, nil
}
