// Package source stands in for a server-side cursor that must be closed to release the connection.
package source

import (
	"errors"
	"sync/atomic"
)

var ErrBroken = errors.New("source: connection lost")

var open atomic.Int64

// OpenCursors reports how many cursors have been opened and not yet closed.
func OpenCursors() int64 { return open.Load() }

type Cursor struct {
	rows      []string
	position  int
	failAfter int
	closed    bool
}

// Open returns a cursor over rows. If failAfter is not negative, the fetch after that many rows fails.
func Open(rows []string, failAfter int) *Cursor {
	open.Add(1)
	return &Cursor{rows: rows, failAfter: failAfter}
}

// Fetch returns the next row. ok is false at the end of the data.
func (c *Cursor) Fetch() (row string, ok bool, err error) {
	if c.failAfter >= 0 && c.position >= c.failAfter {
		return "", false, ErrBroken
	}
	if c.position >= len(c.rows) {
		return "", false, nil
	}
	c.position++
	return c.rows[c.position-1], true, nil
}

// Close releases the cursor. It is safe to call more than once.
func (c *Cursor) Close() {
	if !c.closed {
		c.closed = true
		open.Add(-1)
	}
}
