package solution_concrete

type Int64Column struct{ values []int64 }

func NewInt64Column(values []int64) *Int64Column { return &Int64Column{values: values} }

func (column *Int64Column) At(row int) int64 { return column.values[row] }

func (column *Int64Column) Len() int { return len(column.values) }

// Sum takes the concrete type, so At and Len are inlined into the loop.
func Sum(column *Int64Column) int64 {
	var total int64
	for row := 0; row < column.Len(); row++ {
		total += column.At(row)
	}
	return total
}
