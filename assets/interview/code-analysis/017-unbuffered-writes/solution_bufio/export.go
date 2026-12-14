package solution_bufio

import (
	"bufio"
	"os"
	"strconv"
)

type Row struct {
	ID    int64
	Name  string
	Value float64
}

func WriteRows(file *os.File, rows []Row) error {
	writer := bufio.NewWriter(file)
	for _, row := range rows {
		writer.WriteString(strconv.FormatInt(row.ID, 10))
		writer.WriteByte(',')
		writer.WriteString(row.Name)
		writer.WriteByte(',')
		writer.WriteString(strconv.FormatFloat(row.Value, 'g', -1, 64))
		writer.WriteByte('\n')
	}
	return writer.Flush()
}
