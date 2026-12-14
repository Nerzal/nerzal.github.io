package solution_sentinel

import (
	"errors"
	"fmt"

	"nerzal.github.io/interview/api-design/003-error-design/driver"
)

// These sentinels are the whole error contract. Match them with errors.Is.
var (
	ErrNotFound = errors.New("store: key not found")
	ErrTimeout  = errors.New("store: timeout")
)

type Client struct{ conn *driver.Conn }

func Open() *Client { return &Client{conn: driver.Open()} }

// translate maps driver errors to the library's own errors, so the driver can be replaced.
func translate(err error) error {
	var driverError *driver.Error
	if !errors.As(err, &driverError) {
		return err
	}
	switch driverError.Code {
	case driver.CodeNotFound:
		return ErrNotFound
	case driver.CodeTimeout:
		return ErrTimeout
	}
	return fmt.Errorf("store: driver failure code %d", driverError.Code)
}

func (c *Client) Get(key string) (string, error) {
	value, err := c.conn.Fetch(key)
	if err != nil {
		return "", fmt.Errorf("get %q: %w", key, translate(err))
	}
	return value, nil
}

func (c *Client) Set(key, value string) error {
	if err := c.conn.Store(key, value); err != nil {
		return fmt.Errorf("set %q: %w", key, translate(err))
	}
	return nil
}

func (c *Client) Delete(key string) error {
	if err := c.conn.Remove(key); err != nil {
		return fmt.Errorf("delete %q: %w", key, translate(err))
	}
	return nil
}
