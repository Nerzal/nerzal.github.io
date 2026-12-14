package solution_grow

import "strconv"

type Row struct {
	ID    string
	Value string
}

func BuildRows(ids []int64, values []float64) []Row {
	rows := make([]Row, 0, len(ids))
	for index, id := range ids {
		idText := strconv.FormatInt(id, 10)
		valueText := strconv.FormatFloat(values[index], 'g', -1, 64)
		rows = append(rows, Row{ID: idText, Value: valueText})
	}
	return rows
}
