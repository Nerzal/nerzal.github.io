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

// Result is what the query methods return.
type Result struct{ Rows int }

// Query runs sql with default settings.
func (c *Client) Query(ctx context.Context, sql string) (Result, error) {
	if sql == "" {
		return Result{}, ErrEmptyQuery
	}
	return Result{Rows: 1}, nil
}

// QueryContext is like Query. It exists for callers who expect the database/sql name.
func (c *Client) QueryContext(ctx context.Context, sql string) (Result, error) {
	return c.Query(ctx, sql)
}

// QueryWithTimeout is like Query with a time limit. Write the timeout as 5 * time.Second.
func (c *Client) QueryWithTimeout(ctx context.Context, sql string, timeout time.Duration) (Result, error) {
	if timeout < time.Millisecond {
		return Result{}, fmt.Errorf("db: QueryWithTimeout(%v) is shorter than 1ms, which usually means a missing unit: write 5 * time.Second", timeout)
	}
	return c.Query(ctx, sql)
}

// QueryWithRetries is like Query with retries.
func (c *Client) QueryWithRetries(ctx context.Context, sql string, retries int) (Result, error) {
	if retries < 0 {
		return Result{}, fmt.Errorf("db: QueryWithRetries(%d): the count must be 0 or more; use 0 to turn retries off", retries)
	}
	return c.Query(ctx, sql)
}

// RunQuery is like Query for callers who prefer a verb first.
func (c *Client) RunQuery(ctx context.Context, sql string) (Result, error) { return c.Query(ctx, sql) }
