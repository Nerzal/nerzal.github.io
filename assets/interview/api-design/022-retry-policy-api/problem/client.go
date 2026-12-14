// Package retry is a database client that survives transient failures.
package retry

import "errors"

var ErrTransient = errors.New("retry: transient failure")

// Server runs one statement. It may fail with ErrTransient after it applied the statement.
type Server interface{ Do(sql string) error }

type Client struct{ server Server }

func New(server Server) *Client { return &Client{server: server} }

func (c *Client) Query(sql string) error { return c.run(sql) }
func (c *Client) Exec(sql string) error  { return c.run(sql) }

// run retries transient failures up to three times.
func (c *Client) run(sql string) error {
	var err error
	for attempt := 0; attempt < 3; attempt++ {
		if err = c.server.Do(sql); !errors.Is(err, ErrTransient) {
			return err
		}
	}
	return err
}
