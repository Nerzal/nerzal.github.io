// Package retry is a database client that survives transient failures.
package retry

import "errors"

var ErrTransient = errors.New("retry: transient failure")

// Server runs one statement. It may fail with ErrTransient after it applied the statement.
type Server interface{ Do(sql string) error }

// Policy controls retries of calls that are safe to repeat.
type Policy struct{ MaxAttempts int }

type Option func(*Client)

// WithRetry replaces the default policy of three attempts. MaxAttempts 1 disables retries.
func WithRetry(policy Policy) Option { return func(c *Client) { c.policy = policy } }

type Client struct {
	server Server
	policy Policy
}

func New(server Server, options ...Option) *Client {
	c := &Client{server: server, policy: Policy{MaxAttempts: 3}}
	for _, option := range options {
		option(c)
	}
	return c
}

// Query is read-only and retried according to the policy.
func (c *Client) Query(sql string) error { return c.run(sql, c.policy.MaxAttempts) }

// Exec may change data, so it runs exactly once.
func (c *Client) Exec(sql string) error { return c.run(sql, 1) }

// ExecIdempotent states that running sql twice has the same effect as once, so the policy applies.
func (c *Client) ExecIdempotent(sql string) error { return c.run(sql, c.policy.MaxAttempts) }

func (c *Client) run(sql string, attempts int) error {
	var err error
	for attempt := 0; attempt < max(attempts, 1); attempt++ {
		if err = c.server.Do(sql); !errors.Is(err, ErrTransient) {
			return err
		}
	}
	return err
}
