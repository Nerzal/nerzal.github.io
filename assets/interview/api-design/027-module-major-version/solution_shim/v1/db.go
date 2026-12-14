// Package db is the last 1.x release of a database client. It forwards to version 2.
package db

import (
	"context"
	"time"

	dbv2 "nerzal.github.io/interview/api-design/027-module-major-version/solution_shim/v2"
)

// Deprecated: use example.com/db/v2 DefaultPort.
//
//go:fix inline
const DefaultPort = dbv2.DefaultPort

// Row is an alias, so v1 and v2 rows are the same type and need no conversion.
//
// Deprecated: use example.com/db/v2 Row.
//
//go:fix inline
type Row = dbv2.Row

// Quote escapes a string literal.
//
// Deprecated: use example.com/db/v2 Quote.
//
//go:fix inline
func Quote(s string) string { return dbv2.Quote(s) }

// Client keeps its v1 methods, so it cannot be an alias of the v2 type.
//
// Deprecated: use example.com/db/v2 Client.
type Client struct{ inner *dbv2.Client }

// Open connects to addr. A timeoutSeconds of 0 means no timeout.
//
// Deprecated: use example.com/db/v2 Open.
func Open(addr string, timeoutSeconds int) (*Client, error) {
	inner, err := dbv2.Open(context.Background(), addr, dbv2.WithTimeout(time.Duration(timeoutSeconds)*time.Second))
	if err != nil {
		return nil, err
	}
	return &Client{inner: inner}, nil
}

// Query returns the rows, or nil when something went wrong.
//
// Deprecated: use example.com/db/v2 Client.Query.
func (c *Client) Query(sql string) []Row {
	rows, err := c.inner.Query(context.Background(), sql)
	if err != nil {
		return nil
	}
	return rows
}

// V2 returns the version 2 client, so code can migrate call by call.
func (c *Client) V2() *dbv2.Client { return c.inner }
