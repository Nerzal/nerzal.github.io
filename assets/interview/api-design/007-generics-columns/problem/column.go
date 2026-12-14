package problem

import "fmt"

// Column holds the values of one column for a batch insert. kind is "int64" or "string".
type Column struct {
	name   string
	kind   string
	values []any
}

func NewColumn(name, kind string) *Column { return &Column{name: name, kind: kind} }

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

func (c *Column) Row(i int) any { return c.values[i] }
