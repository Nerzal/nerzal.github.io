// Package db is a small database client.
package db

import (
	"errors"
	"time"
)

var (
	ErrNoAddr      = errors.New("db: addr is required")
	ErrBadTimeout  = errors.New("db: timeout must not be negative")
	ErrBadMaxConns = errors.New("db: max conns must not be negative")
)

// Config describes one client. Addr is required. A zero Timeout or MaxConns selects the default.
// Negative values are errors.
type Config struct {
	Addr     string
	Timeout  time.Duration
	MaxConns int
}

type Client struct{ config Config }

// Deprecated: use [Open], which reports invalid configuration immediately.
func New(config Config) *Client { return &Client{config: config} }

// Open validates config and returns every problem at once, joined with [errors.Join].
func Open(config Config) (*Client, error) {
	if err := validate(config); err != nil {
		return nil, err
	}
	if config.Timeout == 0 {
		config.Timeout = 5 * time.Second
	}
	if config.MaxConns == 0 {
		config.MaxConns = 10
	}
	return &Client{config: config}, nil
}

func validate(config Config) error {
	var problems []error
	if config.Addr == "" {
		problems = append(problems, ErrNoAddr)
	}
	if config.Timeout < 0 {
		problems = append(problems, ErrBadTimeout)
	}
	if config.MaxConns < 0 {
		problems = append(problems, ErrBadMaxConns)
	}
	return errors.Join(problems...)
}

// Query runs sql.
func (c *Client) Query(sql string) error { return validate(c.config) }
