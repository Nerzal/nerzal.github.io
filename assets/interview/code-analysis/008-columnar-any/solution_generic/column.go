package solution_generic

type Column[T uint32 | uint64 | string] struct {
	values []T
}

func (column *Column[T]) Append(value T) {
	column.values = append(column.values, value)
}

func (column *Column[T]) Len() int { return len(column.values) }

func SumUint64[T uint32 | uint64](column *Column[T]) uint64 {
	var total uint64
	for _, value := range column.values {
		total += uint64(value)
	}
	return total
}
