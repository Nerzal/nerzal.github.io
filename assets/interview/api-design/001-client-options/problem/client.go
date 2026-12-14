package problem

import (
	"errors"
	"log"
	"time"
)

// ClientInterface is what NewClient hands out to every caller.
type ClientInterface interface {
	Query(query string) ([]string, error)
	Close() error
}

type client struct {
	addr   string
	user   string
	logger *log.Logger
	closed bool
}

func NewClient(
	addr, user, password string,
	timeout time.Duration, retries int,
	useTLS bool,
	logger *log.Logger,
) (ClientInterface, error) {
	if addr == "" {
		return nil, errors.New("client: invalid address")
	}
	return &client{addr: addr, user: user, logger: logger}, nil
}

func (c *client) Query(query string) ([]string, error) {
	if c.closed {
		return nil, errors.New("client: closed")
	}
	return []string{query}, nil
}

func (c *client) Close() error {
	c.closed = true
	return nil
}
