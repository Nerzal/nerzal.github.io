package solution_floatfixed

import "strconv"

type Row struct {
	ID    int64
	Name  string
	Value float64
}

const estimatedRowBytes = 32

func EncodeRows(rows []Row) []byte {
	out := make([]byte, 0, len(rows)*estimatedRowBytes)
	for _, row := range rows {
		out = strconv.AppendInt(out, row.ID, 10)
		out = append(out, ',')
		out = append(out, row.Name...)
		out = append(out, ',')
		out = strconv.AppendFloat(out, row.Value, 'f', 3, 64)
		out = append(out, '\n')
	}
	return out
}
