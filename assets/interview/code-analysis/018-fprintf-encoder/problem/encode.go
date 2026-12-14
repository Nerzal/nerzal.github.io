package problem

import (
	"bytes"
	"fmt"
)

type Row struct {
	ID    int64
	Name  string
	Value float64
}

func EncodeRows(rows []Row) []byte {
	var out bytes.Buffer
	for _, row := range rows {
		fmt.Fprintf(&out, "%d", row.ID)
		out.WriteByte(',')
		fmt.Fprintf(&out, "%s", row.Name)
		out.WriteByte(',')
		fmt.Fprintf(&out, "%g", row.Value)
		out.WriteByte('\n')
	}
	return out.Bytes()
}
