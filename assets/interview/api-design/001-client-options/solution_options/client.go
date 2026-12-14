package solution_options

import (
	"context"
	"errors"
	"log"
	"net"
	"time"
)

var (
	ErrInvalidAddress = errors.New("client: invalid address")
	ErrClosed         = errors.New("client: closed")
)

type Compression string

const (
	CompressionNone Compression = ""
	CompressionLZ4  Compression = "lz4"
)

// Dialer is satisfied by *net.Dialer.
type Dialer interface {
	DialContext(ctx context.Context, network, address string) (net.Conn, error)
}

// ClientInterface is frozen: adding a method would break every caller that implements it.
type ClientInterface interface {
	Query(query string) ([]string, error)
	Close() error
}

type Client struct {
	addr        string
	user        string
	password    string
	timeout     time.Duration
	retries     int
	useTLS      bool
	logger      *log.Logger
	compression Compression
	dialer      Dialer
	closed      bool
}

type Option func(*Client)

func WithCredentials(user, password string) Option {
	return func(c *Client) { c.user, c.password = user, password }
}
func WithTimeout(timeout time.Duration) Option { return func(c *Client) { c.timeout = timeout } }
func WithRetries(retries int) Option           { return func(c *Client) { c.retries = retries } }
func WithTLS() Option                          { return func(c *Client) { c.useTLS = true } }
func WithLogger(logger *log.Logger) Option     { return func(c *Client) { c.logger = logger } }
func WithCompression(compression Compression) Option {
	return func(c *Client) { c.compression = compression }
}
func WithDialer(dialer Dialer) Option { return func(c *Client) { c.dialer = dialer } }

// New returns the concrete type so new methods can be added without breaking anyone.
func New(addr string, options ...Option) (*Client, error) {
	if addr == "" {
		return nil, ErrInvalidAddress
	}
	client := &Client{addr: addr, timeout: 30 * time.Second, dialer: &net.Dialer{}}
	for _, option := range options {
		option(client)
	}
	return client, nil
}

// Deprecated: use New with options.
func NewClient(
	addr, user, password string,
	timeout time.Duration, retries int,
	useTLS bool,
	logger *log.Logger,
) (ClientInterface, error) {
	options := []Option{WithCredentials(user, password), WithTimeout(timeout), WithRetries(retries), WithLogger(logger)}
	if useTLS {
		options = append(options, WithTLS())
	}
	client, err := New(addr, options...)
	if err != nil {
		return nil, err
	}
	return client, nil
}

func (c *Client) Compression() Compression { return c.compression }

func (c *Client) Ping(ctx context.Context) error {
	connection, err := c.dialer.DialContext(ctx, "tcp", c.addr)
	if err != nil {
		return err
	}
	return connection.Close()
}

func (c *Client) Query(query string) ([]string, error) {
	if c.closed {
		return nil, ErrClosed
	}
	return []string{query}, nil
}

func (c *Client) Close() error {
	c.closed = true
	return nil
}
