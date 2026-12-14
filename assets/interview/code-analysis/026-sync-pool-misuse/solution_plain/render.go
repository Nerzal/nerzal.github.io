package solution_plain

import "strconv"

type Row struct {
	ID   int64
	Name string
}

// Render sizes one buffer for the result up front and returns it, so there is nothing to pool.
func Render(rows []Row) []byte {
	size := 0
	for _, row := range rows {
		size += len(row.Name) + 22
	}
	output := make([]byte, 0, size)
	for _, row := range rows {
		output = strconv.AppendInt(output, row.ID, 10)
		output = append(output, ',')
		output = append(output, row.Name...)
		output = append(output, '\n')
	}
	return output
}

// PooledCapacity is 0: nothing is retained between calls.
func PooledCapacity() int { return 0 }
