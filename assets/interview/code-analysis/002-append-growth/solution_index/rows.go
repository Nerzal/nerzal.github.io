package solution_index

import "strconv"

type Row struct {
	ID    string
	Value string
}

func BuildRows(ids []int64, values []float64) []Row {
	rows := make([]Row, len(ids))
	for index, id := range ids {
		rows[index] = Row{
			ID:    strconv.FormatInt(id, 10),
			Value: strconv.FormatFloat(values[index], 'g', -1, 64),
		}
	}
	return rows
}
