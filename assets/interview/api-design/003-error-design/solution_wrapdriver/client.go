package solution_wrapdriver

import (
	"errors"
	"fmt"

	"nerzal.github.io/interview/api-design/003-error-design/driver"
)

var (
	ErrNotFound = errors.New("store: key not found")
	ErrTimeout  = errors.New("store: timeout")
)

type Client struct{ conn *driver.Conn }

func Open() *Client { return &Client{conn: driver.Open()} }

// wrap keeps all detail: the sentinel and the original driver error.
func wrap(operation, key string, err error) error {
	var driverError *driver.Error
	if errors.As(err, &driverError) {
		switch driverError.Code {
		case driver.CodeNotFound:
			return fmt.Errorf("%s %q: %w: %w", operation, key, ErrNotFound, err)
		case driver.CodeTimeout:
			return fmt.Errorf("%s %q: %w: %w", operation, key, ErrTimeout, err)
		}
	}
	return fmt.Errorf("%s %q: %w", operation, key, err)
}

func (c *Client) Get(key string) (string, error) {
	value, err := c.conn.Fetch(key)
	if err != nil {
		return "", wrap("get", key, err)
	}
	return value, nil
}

func (c *Client) Set(key, value string) error {
	if err := c.conn.Store(key, value); err != nil {
		return wrap("set", key, err)
	}
	return nil
}

func (c *Client) Delete(key string) error {
	if err := c.conn.Remove(key); err != nil {
		return wrap("delete", key, err)
	}
	return nil
}
