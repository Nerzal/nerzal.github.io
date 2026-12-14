package problem

import (
	"bytes"
	"strconv"
)

type Row struct {
	ID    uint64
	Name  string
	Value float64
}

func EncodeRows(rows []Row, sink func([]byte)) {
	for _, row := range rows {
		buffer := new(bytes.Buffer)
		buffer.WriteString(row.Name)
		buffer.WriteByte(',')
		buffer.WriteString(strconv.FormatUint(row.ID, 10))
		buffer.WriteByte(',')
		buffer.WriteString(strconv.FormatFloat(row.Value, 'f', 3, 64))
		buffer.WriteByte('\n')
		sink(buffer.Bytes())
	}
}
