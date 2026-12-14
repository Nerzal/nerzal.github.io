package solution_perrow

import (
	"os"
	"strconv"
)

type Row struct {
	ID    int64
	Name  string
	Value float64
}

func WriteRows(file *os.File, rows []Row) error {
	line := make([]byte, 0, 64)
	for _, row := range rows {
		line = strconv.AppendInt(line[:0], row.ID, 10)
		line = append(line, ',')
		line = append(line, row.Name...)
		line = append(line, ',')
		line = strconv.AppendFloat(line, row.Value, 'g', -1, 64)
		line = append(line, '\n')
		if _, err := file.Write(line); err != nil {
			return err
		}
	}
	return nil
}
