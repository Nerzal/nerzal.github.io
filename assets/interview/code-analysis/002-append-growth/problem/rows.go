package problem

import "fmt"

type Row struct {
	ID    string
	Value string
}

func BuildRows(ids []int64, values []float64) []Row {
	var rows []Row
	for index, id := range ids {
		idText := fmt.Sprint(id)
		valueText := fmt.Sprint(values[index])
		rows = append(rows, Row{ID: idText, Value: valueText})
	}
	return rows
}
