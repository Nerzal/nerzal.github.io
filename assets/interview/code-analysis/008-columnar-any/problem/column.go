package problem

type Column struct {
	values []any
}

func (column *Column) Append(value any) {
	column.values = append(column.values, value)
}

func (column *Column) SumUint64() uint64 {
	var total uint64
	for _, value := range column.values {
		switch typed := value.(type) {
		case uint64:
			total += typed
		case uint32:
			total += uint64(typed)
		}
	}
	return total
}

func (column *Column) Len() int { return len(column.values) }
