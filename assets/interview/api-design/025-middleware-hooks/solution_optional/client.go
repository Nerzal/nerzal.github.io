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

// Tracer receives query events. Further events arrive through optional interfaces such as PingTracer,
// so existing implementations keep compiling when the client learns to report more.
type Tracer interface {
	QueryStart(ctx context.Context, statement string) context.Context
	QueryEnd(ctx context.Context, info QueryInfo)
}

// PingTracer is implemented by tracers that also want to see Ping results.
type PingTracer interface {
	PingEnd(ctx context.Context, err error)
}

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
	if c.tracer != nil {
		ctx = c.tracer.QueryStart(ctx, sql)
	}
	err := run(sql)
	if c.tracer != nil {
		c.tracer.QueryEnd(ctx, QueryInfo{Statement: sql, Err: err})
	}
	return err
}

// Ping checks the server. Only tracers that implement PingTracer are told.
func (c *Client) Ping(ctx context.Context) error {
	if pinger, ok := c.tracer.(PingTracer); ok {
		pinger.PingEnd(ctx, nil)
	}
	return nil
}
