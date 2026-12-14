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

// Config describes one client.
type Config struct {
	Addr     string
	Timeout  time.Duration
	MaxConns int
}

type Client struct{ config Config }

func New(config Config) *Client { return &Client{config: config} }

// Query runs sql.
func (c *Client) Query(sql string) error {
	if c.config.Addr == "" {
		return ErrNoAddr
	}
	if c.config.Timeout < 0 {
		return ErrBadTimeout
	}
	if c.config.MaxConns < 0 {
		return ErrBadMaxConns
	}
	return nil
}
