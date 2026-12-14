package solution_seq

import (
	"iter"

	"nerzal.github.io/interview/api-design/010-iterators/source"
)

type Client struct {
	rows      []string
	failAfter int
}

func NewClient(rows []string, failAfter int) *Client {
	return &Client{rows: rows, failAfter: failAfter}
}

// All yields each row. A failure is yielded once as ("", err) and ends the sequence.
// Breaking out of the range loop stops the iterator, and the deferred Close releases the cursor.
func (c *Client) All(query string) iter.Seq2[string, error] {
	return func(yield func(string, error) bool) {
		cursor := source.Open(c.rows, c.failAfter)
		defer cursor.Close()
		for {
			row, ok, err := cursor.Fetch()
			if err != nil {
				yield("", err)
				return
			}
			if !ok || !yield(row, nil) {
				return
			}
		}
	}
}
