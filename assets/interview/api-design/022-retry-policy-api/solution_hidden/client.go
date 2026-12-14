// Package retry is a database client that survives transient failures.
package retry

import (
	"errors"
	"strings"
)

var ErrTransient = errors.New("retry: transient failure")

// Server runs one statement. It may fail with ErrTransient after it applied the statement.
type Server interface{ Do(sql string) error }

type Client struct{ server Server }

func New(server Server) *Client { return &Client{server: server} }

func (c *Client) Query(sql string) error { return c.run(sql) }
func (c *Client) Exec(sql string) error  { return c.run(sql) }

// run retries unless the statement starts with a write keyword.
func (c *Client) run(sql string) error {
	attempts := 3
	if upper := strings.ToUpper(strings.TrimSpace(sql)); strings.HasPrefix(upper, "INSERT") || strings.HasPrefix(upper, "UPDATE") || strings.HasPrefix(upper, "DELETE") {
		attempts = 1
	}
	var err error
	for attempt := 0; attempt < attempts; attempt++ {
		if err = c.server.Do(sql); !errors.Is(err, ErrTransient) {
			return err
		}
	}
	return err
}
