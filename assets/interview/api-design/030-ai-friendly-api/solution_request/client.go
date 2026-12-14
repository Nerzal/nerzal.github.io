// Package db is a database client.
package db

import (
	"context"
	"errors"
	"fmt"
	"time"
)

var ErrEmptyQuery = errors.New("db: empty SQL text: set Request.SQL, for example Request{SQL: \"SELECT 1\"}")

type Client struct{}

func New() *Client { return &Client{} }

// Result is what Query returns.
type Result struct{ Rows int }

// Request describes one call. The zero value of every field except SQL means 'use the default'.
type Request struct {
	SQL string
	// Timeout limits the call. Zero means 30 seconds. Write 5 * time.Second.
	Timeout time.Duration
	// Retries is how often a failed call is repeated. Zero means no retries.
	Retries int
}

// Query runs the request.
func (c *Client) Query(ctx context.Context, request Request) (Result, error) {
	if request.SQL == "" {
		return Result{}, ErrEmptyQuery
	}
	if request.Timeout != 0 && request.Timeout < time.Millisecond {
		return Result{}, fmt.Errorf("db: Request.Timeout %v is shorter than 1ms, which usually means a missing unit: write Timeout: 5 * time.Second", request.Timeout)
	}
	if request.Retries < 0 {
		return Result{}, fmt.Errorf("db: Request.Retries %d must be 0 or more; leave it unset to turn retries off", request.Retries)
	}
	return Result{Rows: 1}, nil
}
