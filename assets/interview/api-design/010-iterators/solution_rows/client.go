package solution_rows

import "nerzal.github.io/interview/api-design/010-iterators/source"

type Client struct {
	rows      []string
	failAfter int
}

func NewClient(rows []string, failAfter int) *Client {
	return &Client{rows: rows, failAfter: failAfter}
}

// Rows is used like database/sql.Rows: defer rows.Close(), loop with Next, then check Err.
type Rows struct {
	cursor  *source.Cursor
	current string
	err     error
}

func (c *Client) Query(query string) *Rows {
	return &Rows{cursor: source.Open(c.rows, c.failAfter)}
}

// Next closes the cursor itself at the end of the data or on an error, so a fully read Rows cannot leak.
func (r *Rows) Next() bool {
	row, ok, err := r.cursor.Fetch()
	if err != nil {
		r.err = err
	}
	if !ok {
		r.cursor.Close()
		return false
	}
	r.current = row
	return true
}

func (r *Rows) Row() string { return r.current }

func (r *Rows) Err() error { return r.err }

// Close is idempotent. Call it with defer to cover early exits.
func (r *Rows) Close() error {
	r.cursor.Close()
	return nil
}
