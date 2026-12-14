package solution_seqbug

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

func (c *Client) All(query string) iter.Seq2[string, error] {
	return func(yield func(string, error) bool) {
		cursor := source.Open(c.rows, c.failAfter)
		for {
			row, ok, err := cursor.Fetch()
			if err != nil {
				yield("", err)
				cursor.Close()
				return
			}
			if !ok {
				cursor.Close()
				return
			}
			yield(row, nil)
		}
	}
}
