// Package query builds SELECT statements with a fluent API.
package query

import "strings"

type Select struct {
	table      string
	conditions []string
	args       []any
}

func From(table string) *Select { return &Select{table: table} }

// Where adds column op ? and binds the value.
func (s *Select) Where(column, op string, value any) *Select {
	s.conditions = append(s.conditions, column+" "+op+" ?")
	s.args = append(s.args, value)
	return s
}

// Build returns the text with ? placeholders and the bound values in order.
func (s *Select) Build() (string, []any) {
	text := "SELECT * FROM " + s.table
	if len(s.conditions) > 0 {
		text += " WHERE " + strings.Join(s.conditions, " AND ")
	}
	return text, s.args
}
