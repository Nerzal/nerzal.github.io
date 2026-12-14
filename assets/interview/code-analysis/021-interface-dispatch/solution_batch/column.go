package solution_batch

// Column keeps the interface but hands out the whole slice once.
type Column interface {
	Int64s() []int64
}

type Int64Column struct{ values []int64 }

func NewInt64Column(values []int64) *Int64Column { return &Int64Column{values: values} }

func (column *Int64Column) Int64s() []int64 { return column.values }

// Sum pays for one interface call per column instead of two per row.
func Sum(column Column) int64 {
	var total int64
	for _, value := range column.Int64s() {
		total += value
	}
	return total
}
