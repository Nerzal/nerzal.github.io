// Package db is a small database client.
package db

import "fmt"

// Client talks to one database server.
type Client struct{}

// New returns a client.
func New() *Client { return &Client{} }

type queryConfig struct{ async, retry bool }

// QueryOption changes how [Client.QueryWith] runs a statement.
type QueryOption func(*queryConfig)

// Async makes the query return before the server confirms.
func Async() QueryOption { return func(config *queryConfig) { config.async = true } }

// Retry runs the query once more after an error.
func Retry() QueryOption { return func(config *queryConfig) { config.retry = true } }

// QueryWith runs sql with the given options. New settings become new options, never new parameters.
func (c *Client) QueryWith(sql string, options ...QueryOption) string {
	var config queryConfig
	for _, option := range options {
		option(&config)
	}
	return fmt.Sprintf("%s async=%t retry=%t", sql, config.async, config.retry)
}

// Deprecated: use [Client.QueryWith] with [Async] and [Retry].
func (c *Client) Query(sql string, async bool, retry bool) string {
	var options []QueryOption
	if async {
		options = append(options, Async())
	}
	if retry {
		options = append(options, Retry())
	}
	return c.QueryWith(sql, options...)
}
