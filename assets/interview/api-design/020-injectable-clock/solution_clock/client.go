// Package db is a small database client.
package db

import (
	"math/rand/v2"
	"time"
)

// Client retries failed operations. Time and randomness come from the client, not from the process.
type Client struct {
	sleep  func(time.Duration)
	jitter func(limit time.Duration) time.Duration
}

// Option changes one setting of a new [Client].
type Option func(*Client)

// WithSleep replaces time.Sleep. Tests pass a function that records the delay and returns at once.
func WithSleep(sleep func(time.Duration)) Option { return func(c *Client) { c.sleep = sleep } }

// WithJitter replaces the random part of each delay. The result must be in [0, limit).
func WithJitter(jitter func(limit time.Duration) time.Duration) Option {
	return func(c *Client) { c.jitter = jitter }
}

func New(options ...Option) *Client {
	client := &Client{sleep: time.Sleep, jitter: func(limit time.Duration) time.Duration { return rand.N(limit) }}
	for _, option := range options {
		option(client)
	}
	return client
}

// Do runs op up to four times with exponential backoff and jitter.
func (c *Client) Do(op func() error) error {
	delay := 100 * time.Millisecond
	var err error
	for attempt := range 4 {
		if err = op(); err == nil {
			return nil
		}
		if attempt < 3 {
			c.sleep(delay + c.jitter(delay))
			delay *= 2
		}
	}
	return err
}
