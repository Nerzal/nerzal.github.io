// Package db is a small database client.
package db

// QueryError says which statement failed.
type QueryError struct{ SQL string }

func (e *QueryError) Error() string { return "query failed: " + e.SQL }

type Client struct{}

// Exec runs sql. It fails for an empty statement.
func (c *Client) Exec(sql string) error {
	var err *QueryError
	if sql == "" {
		err = &QueryError{SQL: sql}
	}
	return err
}

// Result is sent to API clients as JSON.
type Result struct {
	Rows []string `json:"rows"`
}

func (c *Client) Query(sql string) Result {
	var rows []string
	if sql == "SELECT 1" {
		rows = append(rows, "1")
	}
	return Result{Rows: rows}
}
