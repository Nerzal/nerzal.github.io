package solution_quote

import "strconv"

type Row struct {
	Active bool
	Amount float64
	ID     int64
	Name   string
	Region string
}

// Encode quotes strings with strconv, which follows Go syntax and not JSON.
func Encode(rows []Row) []byte {
	buffer := make([]byte, 0, 80*len(rows)+2)
	buffer = append(buffer, '[')
	for index, row := range rows {
		if index > 0 {
			buffer = append(buffer, ',')
		}
		buffer = append(buffer, `{"active":`...)
		buffer = strconv.AppendBool(buffer, row.Active)
		buffer = append(buffer, `,"amount":`...)
		buffer = strconv.AppendFloat(buffer, row.Amount, 'f', -1, 64)
		buffer = append(buffer, `,"id":`...)
		buffer = strconv.AppendInt(buffer, row.ID, 10)
		buffer = append(buffer, `,"name":`...)
		buffer = strconv.AppendQuote(buffer, row.Name)
		buffer = append(buffer, `,"region":`...)
		buffer = strconv.AppendQuote(buffer, row.Region)
		buffer = append(buffer, '}')
	}
	return append(buffer, ']')
}
