// Package query builds statements from constant text and bound arguments.
package query

import (
	"fmt"
	"strings"
)

// text can only be created from constants: an untyped string constant converts implicitly,
// a string variable does not, and the type is unexported so callers cannot convert it either.
type text string

type Statement struct {
	sql  string
	args []any
}

// Stmt takes SQL with ? placeholders. Values travel as args and never become part of the text.
func Stmt(sql text, args ...any) Statement { return Statement{sql: string(sql), args: args} }

// Build checks the placeholder count and returns the text and its arguments.
func (s Statement) Build() (string, []any, error) {
	if want := strings.Count(s.sql, "?"); want != len(s.args) {
		return "", nil, fmt.Errorf("query: %d placeholders but %d arguments", want, len(s.args))
	}
	return s.sql, s.args, nil
}
