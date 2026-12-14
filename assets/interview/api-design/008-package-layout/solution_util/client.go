package client

import (
	"errors"
	"time"

	"nerzal.github.io/interview/api-design/008-package-layout/solution_util/util"
)

type Config struct {
	Addr    string
	Timeout time.Duration
}

type Client struct {
	config Config
	pool   *util.Pool
}

func New(config Config) (*Client, error) {
	if host, _ := util.ParseAddr(config.Addr); host == "" {
		return nil, errors.New("client: address must be host:port")
	}
	return &Client{config: config, pool: &util.Pool{Size: 4}}, nil
}

func (c *Client) Timeout() time.Duration { return c.config.Timeout }
