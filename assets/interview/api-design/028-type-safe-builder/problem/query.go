// Package query builds SELECT statements.
package query

import "strings"

type Query struct {
	table   string
	clauses []string
}

func From(table string) *Query { return &Query{table: table} }

// Where adds a condition. Conditions are joined with AND.
func (q *Query) Where(clause string) *Query {
	q.clauses = append(q.clauses, clause)
	return q
}

// SQL returns the statement text.
func (q *Query) SQL() string {
	text := "SELECT * FROM " + q.table
	if len(q.clauses) > 0 {
		text += " WHERE " + strings.Join(q.clauses, " AND ")
	}
	return text
}
