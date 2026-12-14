// Package batch is a database client with a bulk insert.
package batch

import "errors"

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

// InsertMany stores every row in one request.
func (c *Client) InsertMany(rows []Row) error {
	if _, err := c.server.Insert(rows); err != nil {
		return errors.New("batch: insert failed")
	}
	return nil
}
