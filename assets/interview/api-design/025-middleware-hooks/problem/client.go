// Package hooks is a database client with tracing.
package hooks

import (
	"context"
	"errors"
)

// Tracer is modelled on one tracing vendor's span API.
type Tracer interface {
	StartSpan(ctx context.Context, name string) (context.Context, Span)
}

type Span interface {
	SetAttribute(key, value string)
	RecordError(err error)
	End()
}

// DefaultTracer is used by every client in the process.
var DefaultTracer Tracer

var errBad = errors.New("hooks: bad statement")

type Client struct{}

func New() *Client { return &Client{} }

func (c *Client) Query(ctx context.Context, sql string) error {
	if DefaultTracer != nil {
		var span Span
		ctx, span = DefaultTracer.StartSpan(ctx, "db.query")
		span.SetAttribute("db.statement", sql)
		defer span.End()
		if sql == "bad" {
			span.RecordError(errBad)
		}
	}
	_ = ctx
	if sql == "bad" {
		return errBad
	}
	return nil
}
