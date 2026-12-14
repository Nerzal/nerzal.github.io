// Package retry is a database client that survives transient failures.
package retry

import "errors"

var ErrTransient = errors.New("retry: transient failure")

// Server runs one statement. It may fail with ErrTransient after it applied the statement.
type Server interface{ Do(sql string) error }

type CallOption func(*callSettings)

type callSettings struct{ attempts int }

// Idempotent allows up to three attempts for a statement that is safe to repeat.
func Idempotent() CallOption { return func(s *callSettings) { s.attempts = 3 } }

type Client struct{ server Server }

func New(server Server) *Client { return &Client{server: server} }

func (c *Client) Query(sql string) error { return c.run(sql, 3) }

// Exec runs once unless the caller passes Idempotent.
func (c *Client) Exec(sql string, options ...CallOption) error {
	settings := callSettings{attempts: 1}
	for _, option := range options {
		option(&settings)
	}
	return c.run(sql, settings.attempts)
}

func (c *Client) run(sql string, attempts int) error {
	var err error
	for attempt := 0; attempt < attempts; attempt++ {
		if err = c.server.Do(sql); !errors.Is(err, ErrTransient) {
			return err
		}
	}
	return err
}
