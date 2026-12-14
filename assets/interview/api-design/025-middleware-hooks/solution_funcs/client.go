// Package hooks is a database client with observability hooks.
package hooks

import (
	"context"
	"errors"
)

var errBad = errors.New("hooks: bad statement")

// QueryInfo describes a finished query. New fields may be added in minor releases.
type QueryInfo struct {
	Statement string
	Err       error
}

type Option func(*Client)

// Hooks are optional callbacks. A nil field is skipped. Always use keyed fields, because fields are added over time.
type Hooks struct {
	// QueryStart may return a derived context, for example one that carries a span.
	QueryStart func(ctx context.Context, statement string) context.Context
	QueryEnd   func(ctx context.Context, info QueryInfo)
}

func WithHooks(hooks Hooks) Option { return func(c *Client) { c.hooks = hooks } }

type Client struct{ hooks Hooks }

func New(options ...Option) *Client {
	c := &Client{}
	for _, option := range options {
		option(c)
	}
	return c
}

func run(sql string) error {
	if sql == "bad" {
		return errBad
	}
	return nil
}

func (c *Client) Query(ctx context.Context, sql string) error {
	if c.hooks.QueryStart != nil {
		ctx = c.hooks.QueryStart(ctx, sql)
	}
	err := run(sql)
	if c.hooks.QueryEnd != nil {
		c.hooks.QueryEnd(ctx, QueryInfo{Statement: sql, Err: err})
	}
	return err
}
