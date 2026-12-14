// Package db is a small database client.
package db

import (
	"fmt"
	"sync"
	"time"
)

var (
	mutex          sync.RWMutex
	defaultTimeout = 5 * time.Second
)

// SetDefaultTimeout changes the timeout of every client created afterwards. It is safe for concurrent use.
func SetDefaultTimeout(timeout time.Duration) {
	mutex.Lock()
	defer mutex.Unlock()
	defaultTimeout = timeout
}

type Client struct{ timeout time.Duration }

func NewClient() *Client {
	mutex.RLock()
	defer mutex.RUnlock()
	return &Client{timeout: defaultTimeout}
}

func (c *Client) Timeout() time.Duration { return c.timeout }

var defaultClient = NewClient()

func Query(sql string) string { return fmt.Sprintf("%s (timeout %s)", sql, defaultClient.Timeout()) }
