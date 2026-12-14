// Package query builds SELECT statements with typed columns.
package query

import (
	"cmp"
	"strings"
)

// identifier can only be created from constants, so table and column names never come from user input.
type identifier string

// Column is a column whose values have type T.
type Column[T any] struct{ name identifier }

func NewColumn[T any](name identifier) Column[T] { return Column[T]{name: name} }

type Condition struct {
	sql string
	arg any
}

// Eq is a method: it only uses the receiver's own type parameter T.
func (c Column[T]) Eq(value T) Condition { return Condition{string(c.name) + " = ?", value} }

// Gt needs T to be ordered. A method cannot narrow the constraint of the receiver's T (any), so it is a function.
func Gt[T cmp.Ordered](column Column[T], value T) Condition {
	return Condition{string(column.name) + " > ?", value}
}

type Select struct {
	table      identifier
	conditions []Condition
}

func From(table identifier) *Select { return &Select{table: table} }

func (s *Select) Where(conditions ...Condition) *Select {
	s.conditions = append(s.conditions, conditions...)
	return s
}

// Build returns the text with ? placeholders and the bound values in order.
func (s *Select) Build() (string, []any) {
	parts := make([]string, len(s.conditions))
	args := make([]any, len(s.conditions))
	for i, condition := range s.conditions {
		parts[i], args[i] = condition.sql, condition.arg
	}
	text := "SELECT * FROM " + string(s.table)
	if len(parts) > 0 {
		text += " WHERE " + strings.Join(parts, " AND ")
	}
	return text, args
}
