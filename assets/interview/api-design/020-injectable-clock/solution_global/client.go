// Package db is a small database client.
package db

import (
	"math/rand/v2"
	"time"
)

// Sleep is used between retries. Tests may replace it.
var Sleep = time.Sleep

type Client struct{}

func New() *Client { return &Client{} }

// Do runs op up to four times with exponential backoff and jitter.
func (c *Client) Do(op func() error) error {
	delay := 100 * time.Millisecond
	var err error
	for attempt := range 4 {
		if err = op(); err == nil {
			return nil
		}
		if attempt < 3 {
			Sleep(delay + rand.N(delay))
			delay *= 2
		}
	}
	return err
}
