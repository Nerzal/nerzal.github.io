package solution_append

import (
	"strconv"
	"unicode/utf8"
)

type Row struct {
	Active bool
	Amount float64
	ID     int64
	Name   string
	Region string
}

const hex = "0123456789abcdef"

// Encode appends every row to one buffer. shortcut: finite floats only (NaN and Inf would be written as invalid JSON); json.Marshal returns an error instead.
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
		buffer = appendString(buffer, row.Name)
		buffer = append(buffer, `,"region":`...)
		buffer = appendString(buffer, row.Region)
		buffer = append(buffer, '}')
	}
	return append(buffer, ']')
}

func appendString(buffer []byte, text string) []byte {
	buffer = append(buffer, '"')
	for _, character := range text {
		switch {
		case character == '"' || character == '\\':
			buffer = append(buffer, '\\', byte(character))
		case character == '\n':
			buffer = append(buffer, '\\', 'n')
		case character == '\r':
			buffer = append(buffer, '\\', 'r')
		case character == '\t':
			buffer = append(buffer, '\\', 't')
		case character == '\b':
			buffer = append(buffer, '\\', 'b')
		case character == '\f':
			buffer = append(buffer, '\\', 'f')
		case character < 0x20 || character == '<' || character == '>' || character == '&' || character == ' ' || character == ' ':
			buffer = append(buffer, '\\', 'u', hex[character>>12&0xf], hex[character>>8&0xf], hex[character>>4&0xf], hex[character&0xf])
		default:
			buffer = utf8.AppendRune(buffer, character)
		}
	}
	return append(buffer, '"')
}
