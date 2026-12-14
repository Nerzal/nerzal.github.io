package client

import (
	"errors"
	"strings"
	"time"
)

// ConnectionPool is exported so that tests in other packages can fill it.
type ConnectionPool struct {
	Size  int
	Conns []string
}

// ClientConfig configures a Client.
type ClientConfig struct {
	Addr    string
	Timeout time.Duration
}

// Client talks to the database.
type Client struct {
	Config ClientConfig
	Pool   *ConnectionPool
}

func NewClient(config ClientConfig) (*Client, error) {
	if _, _, found := strings.Cut(config.Addr, ":"); !found {
		return nil, errors.New("client: address must be host:port")
	}
	return &Client{Config: config, Pool: &ConnectionPool{Size: 4}}, nil
}

// ParseAddr is exported because other files in this repository might need it.
func ParseAddr(addr string) (host, port string) {
	host, port, _ = strings.Cut(addr, ":")
	return host, port
}
