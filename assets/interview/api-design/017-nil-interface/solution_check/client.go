// Package db is a small database client.
package db

import "reflect"

// IsNil reports whether err is nil or holds a nil pointer. Callers must use it instead of err != nil.
func IsNil(err error) bool {
	if err == nil {
		return true
	}
	value := reflect.ValueOf(err)
	return value.Kind() == reflect.Pointer && value.IsNil()
}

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
	rows := []string{}
	if sql == "SELECT 1" {
		rows = append(rows, "1")
	}
	return Result{Rows: rows}
}
