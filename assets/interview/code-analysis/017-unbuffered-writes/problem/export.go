package problem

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
	for _, row := range rows {
		if _, err := file.WriteString(strconv.FormatInt(row.ID, 10)); err != nil {
			return err
		}
		if _, err := file.WriteString(","); err != nil {
			return err
		}
		if _, err := file.WriteString(row.Name); err != nil {
			return err
		}
		if _, err := file.WriteString(","); err != nil {
			return err
		}
		if _, err := file.WriteString(strconv.FormatFloat(row.Value, 'g', -1, 64) + "\n"); err != nil {
			return err
		}
	}
	return nil
}
