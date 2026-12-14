package client

import (
	"errors"
	"strings"
	"time"

	"nerzal.github.io/interview/api-design/008-package-layout/solution_clean/internal/pool"
)

// Config configures a Client. Zero values select defaults.
type Config struct {
	Addr    string
	Timeout time.Duration
}

// Client talks to the database. It has no exported fields, so invariants stay in New.
type Client struct {
	config Config
	pool   *pool.Pool
}

func New(config Config) (*Client, error) {
	if _, _, found := strings.Cut(config.Addr, ":"); !found {
		return nil, errors.New("client: address must be host:port")
	}
	if config.Timeout == 0 {
		config.Timeout = 30 * time.Second
	}
	return &Client{config: config, pool: pool.New(4)}, nil
}

func (c *Client) Timeout() time.Duration { return c.config.Timeout }
func (c *Client) PoolSize() int          { return c.pool.Size() }
