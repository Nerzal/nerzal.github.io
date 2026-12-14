// Package driver stands in for a third-party database driver that the client library wraps.
package driver

import "fmt"

type Code int

const (
	CodeNotFound Code = 404
	CodeTimeout  Code = 504
)

type Error struct {
	Code    Code
	Message string
}

func (e *Error) Error() string { return fmt.Sprintf("driver: %d %s", e.Code, e.Message) }

type Conn struct{ data map[string]string }

func Open() *Conn { return &Conn{data: map[string]string{"a": "1"}} }

func (c *Conn) Fetch(key string) (string, error) {
	if key == "slow" {
		return "", &Error{Code: CodeTimeout, Message: "read timed out"}
	}
	value, found := c.data[key]
	if !found {
		return "", &Error{Code: CodeNotFound, Message: "no such key"}
	}
	return value, nil
}

func (c *Conn) Store(key, value string) error {
	if key == "slow" {
		return &Error{Code: CodeTimeout, Message: "write timed out"}
	}
	c.data[key] = value
	return nil
}

func (c *Conn) Remove(key string) error {
	if key == "slow" {
		return &Error{Code: CodeTimeout, Message: "write timed out"}
	}
	if _, found := c.data[key]; !found {
		return &Error{Code: CodeNotFound, Message: "no such key"}
	}
	delete(c.data, key)
	return nil
}
