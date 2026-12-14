package solution_typed

import (
	"errors"
	"fmt"

	"nerzal.github.io/interview/api-design/003-error-design/driver"
)

var (
	ErrNotFound = errors.New("store: key not found")
	ErrTimeout  = errors.New("store: timeout")
)

// OpError says which operation on which key failed. Err is one of the sentinels above.
type OpError struct {
	Op  string
	Key string
	Err error
}

func (e *OpError) Error() string { return fmt.Sprintf("%s %q: %v", e.Op, e.Key, e.Err) }
func (e *OpError) Unwrap() error { return e.Err }

type Client struct{ conn *driver.Conn }

func Open() *Client { return &Client{conn: driver.Open()} }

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
		return "", &OpError{Op: "get", Key: key, Err: translate(err)}
	}
	return value, nil
}

func (c *Client) Set(key, value string) error {
	if err := c.conn.Store(key, value); err != nil {
		return &OpError{Op: "set", Key: key, Err: translate(err)}
	}
	return nil
}

func (c *Client) Delete(key string) error {
	if err := c.conn.Remove(key); err != nil {
		return &OpError{Op: "delete", Key: key, Err: translate(err)}
	}
	return nil
}
