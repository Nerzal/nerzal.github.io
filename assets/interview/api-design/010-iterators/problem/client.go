package problem

import "nerzal.github.io/interview/api-design/010-iterators/source"

type Client struct {
	rows      []string
	failAfter int
}

func NewClient(rows []string, failAfter int) *Client {
	return &Client{rows: rows, failAfter: failAfter}
}

type Rows struct {
	cursor  *source.Cursor
	current string
	err     error
}

func (c *Client) Query(query string) *Rows {
	return &Rows{cursor: source.Open(c.rows, c.failAfter)}
}

func (r *Rows) Next() bool {
	row, ok, err := r.cursor.Fetch()
	r.err = err
	r.current = row
	return ok
}

func (r *Rows) Row() string { return r.current }

func (r *Rows) Err() error { return r.err }

func (r *Rows) Close() error {
	r.cursor.Close()
	return nil
}
