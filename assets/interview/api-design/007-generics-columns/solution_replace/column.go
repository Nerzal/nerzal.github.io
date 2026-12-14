package solution_replace

// Value lists the Go types the encoder can write.
type Value interface{ ~int64 | ~float64 | ~string }

type Column[T Value] struct {
	name   string
	values []T
}

func NewColumn[T Value](name string) *Column[T] { return &Column[T]{name: name} }

func (c *Column[T]) Append(v T)  { c.values = append(c.values, v) }
func (c *Column[T]) Row(i int) T { return c.values[i] }
