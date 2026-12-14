package solution_config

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

// Config: the zero value of every field except Addr is a usable default.
// Callers must use keyed literals so new fields stay non-breaking.
type Config struct {
	Addr        string
	User        string
	Password    string
	Timeout     time.Duration // zero means 30 seconds
	Retries     int
	UseTLS      bool
	Logger      *log.Logger
	Compression Compression
	Dialer      Dialer // nil means &net.Dialer{}
}

type Client struct {
	config Config
	closed bool
}

func Open(config Config) (*Client, error) {
	if config.Addr == "" {
		return nil, ErrInvalidAddress
	}
	if config.Timeout == 0 {
		config.Timeout = 30 * time.Second
	}
	if config.Dialer == nil {
		config.Dialer = &net.Dialer{}
	}
	return &Client{config: config}, nil
}

// Deprecated: use Open with a Config.
func NewClient(
	addr, user, password string,
	timeout time.Duration, retries int,
	useTLS bool,
	logger *log.Logger,
) (ClientInterface, error) {
	client, err := Open(Config{Addr: addr, User: user, Password: password, Timeout: timeout, Retries: retries, UseTLS: useTLS, Logger: logger})
	if err != nil {
		return nil, err
	}
	return client, nil
}

func (c *Client) Compression() Compression { return c.config.Compression }

func (c *Client) Ping(ctx context.Context) error {
	connection, err := c.config.Dialer.DialContext(ctx, "tcp", c.config.Addr)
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
