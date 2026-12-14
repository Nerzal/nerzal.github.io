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

// Writer buffers at most limit rows. Close flushes the rest and must be checked.
type Writer struct{ batch *buffer }

func (c *Client) NewWriter(limit int) *Writer {
	return &Writer{batch: &buffer{client: c, limit: limit}}
}

func (w *Writer) Write(row Row) error { return w.batch.Append(row) }
func (w *Writer) Close() error        { return w.batch.Send() }

type buffer struct {
	client  *Client
	limit   int
	pending []Row
	sent    int
}

func (b *buffer) Append(row Row) error {
	b.pending = append(b.pending, row)
	if len(b.pending) < b.limit {
		return nil
	}
	return b.Send()
}

func (b *buffer) Send() error {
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
