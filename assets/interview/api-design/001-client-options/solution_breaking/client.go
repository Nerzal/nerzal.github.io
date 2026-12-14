package solution_breaking

import (
	"context"
	"errors"
	"log"
	"net"
	"time"
)

type Dialer interface {
	DialContext(ctx context.Context, network, address string) (net.Conn, error)
}

// ClientInterface gained Ping: every caller-side fake that implements it stops compiling.
type ClientInterface interface {
	Query(query string) ([]string, error)
	Ping(ctx context.Context) error
	Close() error
}

type client struct {
	addr        string
	compression string
	dialer      Dialer
	closed      bool
}

// NewClient gained two positional parameters: every existing call site stops compiling.
func NewClient(
	addr, user, password string,
	timeout time.Duration, retries int,
	useTLS bool,
	logger *log.Logger,
	compression string,
	dialer Dialer,
) (ClientInterface, error) {
	if addr == "" {
		return nil, errors.New("client: invalid address")
	}
	return &client{addr: addr, compression: compression, dialer: dialer}, nil
}

func (c *client) Ping(ctx context.Context) error {
	connection, err := c.dialer.DialContext(ctx, "tcp", c.addr)
	if err != nil {
		return err
	}
	return connection.Close()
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
