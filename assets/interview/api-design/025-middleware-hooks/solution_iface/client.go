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

// Tracer receives query events. Implementations must provide every method.
type Tracer interface {
	QueryStart(ctx context.Context, statement string) context.Context
	QueryEnd(ctx context.Context, info QueryInfo)
}

type nopTracer struct{}

func (nopTracer) QueryStart(ctx context.Context, _ string) context.Context { return ctx }
func (nopTracer) QueryEnd(context.Context, QueryInfo)                      {}

func WithTracer(tracer Tracer) Option { return func(c *Client) { c.tracer = tracer } }

type Client struct{ tracer Tracer }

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
	tracer := c.tracer
	if tracer == nil {
		tracer = nopTracer{}
	}
	ctx = tracer.QueryStart(ctx, sql)
	err := run(sql)
	tracer.QueryEnd(ctx, QueryInfo{Statement: sql, Err: err})
	return err
}
