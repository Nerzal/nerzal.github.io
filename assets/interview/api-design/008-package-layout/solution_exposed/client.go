package client

import (
	"errors"
	"strings"
	"time"

	"nerzal.github.io/interview/api-design/008-package-layout/solution_exposed/internal/pool"
)

type Config struct {
	Addr    string
	Timeout time.Duration
}

type Client struct {
	Config Config
	Pool   *pool.Pool
}

func New(config Config) (*Client, error) {
	if _, _, found := strings.Cut(config.Addr, ":"); !found {
		return nil, errors.New("client: address must be host:port")
	}
	return &Client{Config: config, Pool: pool.New(4)}, nil
}
