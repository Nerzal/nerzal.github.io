package solution_typed

type Uint64Column struct {
	values []uint64
}

func (column *Uint64Column) Append(value uint64) {
	column.values = append(column.values, value)
}

func (column *Uint64Column) SumUint64() uint64 {
	var total uint64
	for _, value := range column.values {
		total += value
	}
	return total
}

func (column *Uint64Column) Len() int { return len(column.values) }
