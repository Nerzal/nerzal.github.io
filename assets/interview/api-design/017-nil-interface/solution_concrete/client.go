// Package db is a small database client.
package db

// QueryError says which statement failed.
type QueryError struct{ SQL string }

func (e *QueryError) Error() string { return "query failed: " + e.SQL }

type Client struct{}

// Exec runs sql. It fails for an empty statement.
func (c *Client) Exec(sql string) *QueryError {
	if sql == "" {
		return &QueryError{SQL: sql}
	}
	return nil
}

// Result is sent to API clients as JSON.
type Result struct {
	Rows []string `json:"rows"`
}

func (c *Client) Query(sql string) Result {
	rows := []string{}
	if sql == "SELECT 1" {
		rows = append(rows, "1")
	}
	return Result{Rows: rows}
}
