// Package db is a database client.
package db

import (
	"errors"
	"strconv"
	"time"
)

type Client struct{}

func New() *Client { return &Client{} }

// Do runs an operation. Supported ops: "query", "exec". Options: "timeout" and "retries".
func (c *Client) Do(op string, opts map[string]string) (int, error) {
	if op != "query" && op != "exec" {
		return 0, errors.New("db: invalid operation")
	}
	if text, ok := opts["timeout"]; ok {
		if _, err := time.ParseDuration(text); err != nil {
			return 0, errors.New("db: invalid option")
		}
	}
	if text, ok := opts["retries"]; ok {
		if _, err := strconv.Atoi(text); err != nil {
			return 0, errors.New("db: invalid option")
		}
	}
	return 1, nil
}
