package problem

import (
	"errors"
	"fmt"

	"nerzal.github.io/interview/api-design/003-error-design/driver"
)

type Client struct{ conn *driver.Conn }

func Open() *Client { return &Client{conn: driver.Open()} }

func (c *Client) Get(key string) (string, error) {
	value, err := c.conn.Fetch(key)
	if err != nil {
		return "", err
	}
	return value, nil
}

func (c *Client) Set(key, value string) error {
	if err := c.conn.Store(key, value); err != nil {
		return fmt.Errorf("set %q: %v", key, err)
	}
	return nil
}

func (c *Client) Delete(key string) error {
	if err := c.conn.Remove(key); err != nil {
		return errors.New("key not found")
	}
	return nil
}
