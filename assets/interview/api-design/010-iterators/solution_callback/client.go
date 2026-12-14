package solution_callback

import (
	"errors"

	"nerzal.github.io/interview/api-design/010-iterators/source"
)

// ErrStop ends Each early without reporting an error.
var ErrStop = errors.New("stop iteration")

type Client struct {
	rows      []string
	failAfter int
}

func NewClient(rows []string, failAfter int) *Client {
	return &Client{rows: rows, failAfter: failAfter}
}

// Each calls fn for every row and always releases the cursor before it returns.
func (c *Client) Each(query string, fn func(row string) error) error {
	cursor := source.Open(c.rows, c.failAfter)
	defer cursor.Close()
	for {
		row, ok, err := cursor.Fetch()
		if err != nil || !ok {
			return err
		}
		if err := fn(row); err != nil {
			if errors.Is(err, ErrStop) {
				return nil
			}
			return err
		}
	}
}
