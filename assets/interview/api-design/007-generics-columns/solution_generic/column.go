package solution_generic

import (
	"fmt"
	"strings"
)

// Value lists the Go types the encoder can write. ~ also admits named types such as type UserID int64.
type Value interface{ ~int64 | ~float64 | ~string }

// Described is what a table needs from a column of any type. TypedColumn[int64] and
// TypedColumn[string] are different types, so mixed columns are held through this interface.
type Described interface {
	Name() string
	Len() int
}

type TypedColumn[T Value] struct {
	name   string
	values []T
}

func NewTypedColumn[T Value](name string) *TypedColumn[T] { return &TypedColumn[T]{name: name} }

func (c *TypedColumn[T]) Append(v T)   { c.values = append(c.values, v) }
func (c *TypedColumn[T]) Row(i int) T  { return c.values[i] }
func (c *TypedColumn[T]) Name() string { return c.name }
func (c *TypedColumn[T]) Len() int     { return len(c.values) }

func Summary(columns ...Described) string {
	parts := make([]string, 0, len(columns))
	for _, column := range columns {
		parts = append(parts, fmt.Sprintf("%s=%d", column.Name(), column.Len()))
	}
	return strings.Join(parts, ",")
}

// Deprecated: use TypedColumn. Column stays so that v1 code keeps compiling.
type Column struct {
	name   string
	kind   string
	values []any
}

// Deprecated: use NewTypedColumn.
func NewColumn(name, kind string) *Column { return &Column{name: name, kind: kind} }

// Deprecated: use TypedColumn.Append.
func (c *Column) Append(v any) error {
	switch c.kind {
	case "int64":
		if _, ok := v.(int64); !ok {
			return fmt.Errorf("column %s: want int64, got %T", c.name, v)
		}
	case "string":
		if _, ok := v.(string); !ok {
			return fmt.Errorf("column %s: want string, got %T", c.name, v)
		}
	}
	c.values = append(c.values, v)
	return nil
}

// Deprecated: use TypedColumn.Row.
func (c *Column) Row(i int) any { return c.values[i] }
