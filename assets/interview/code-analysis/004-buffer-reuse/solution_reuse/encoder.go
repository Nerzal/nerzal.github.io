package solution_reuse

import "strconv"

type Row struct {
	ID    uint64
	Name  string
	Value float64
}

func EncodeRows(rows []Row, sink func([]byte)) {
	buffer := make([]byte, 0, 128)
	for _, row := range rows {
		buffer = append(buffer[:0], row.Name...)
		buffer = append(buffer, ',')
		buffer = strconv.AppendUint(buffer, row.ID, 10)
		buffer = append(buffer, ',')
		buffer = strconv.AppendFloat(buffer, row.Value, 'f', 3, 64)
		buffer = append(buffer, '\n')
		sink(buffer)
	}
}
