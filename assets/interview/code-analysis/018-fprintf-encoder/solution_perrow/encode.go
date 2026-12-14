package solution_perrow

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
		fmt.Fprintf(&out, "%d,%s,%g\n", row.ID, row.Name, row.Value)
	}
	return out.Bytes()
}
