// Package batch is a database client with a bulk insert.
package batch

import "fmt"

type Row struct {
	ID   int
	Name string
}

// Server stores rows in order and returns how many it stored before the first failure.
type Server interface {
	Insert(rows []Row) (stored int, err error)
}

type Client struct{ server Server }

func New(server Server) *Client { return &Client{server: server} }

// BatchError reports the position of the first row that was not stored.
type BatchError struct {
	Index int
	Err   error
}

func (e *BatchError) Error() string { return fmt.Sprintf("batch: row %d: %v", e.Index, e.Err) }
func (e *BatchError) Unwrap() error { return e.Err }

// InsertMany stores every row in one request and reports the first row that failed.
func (c *Client) InsertMany(rows []Row) error {
	stored, err := c.server.Insert(rows)
	if err != nil {
		return &BatchError{Index: stored, Err: err}
	}
	return nil
}
