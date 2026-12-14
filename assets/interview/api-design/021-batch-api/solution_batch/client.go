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

// Batch buffers at most limit rows and sends them when the buffer is full.
type Batch struct {
	client  *Client
	limit   int
	pending []Row
	sent    int
}

func (c *Client) NewBatch(limit int) *Batch { return &Batch{client: c, limit: limit} }

// Append adds a row and flushes when limit rows are buffered.
func (b *Batch) Append(row Row) error {
	b.pending = append(b.pending, row)
	if len(b.pending) < b.limit {
		return nil
	}
	return b.Send()
}

// Send flushes the buffered rows. After an error the batch is empty and unusable.
func (b *Batch) Send() error {
	if len(b.pending) == 0 {
		return nil
	}
	stored, err := b.client.server.Insert(b.pending)
	b.sent += stored
	b.pending = nil
	if err != nil {
		return &BatchError{Index: b.sent, Err: err}
	}
	return nil
}
