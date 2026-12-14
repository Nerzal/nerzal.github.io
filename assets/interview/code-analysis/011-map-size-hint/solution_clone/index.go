package solution_clone

import "maps"

type Row struct {
	ID   int64
	Name string
}

func IndexByID(rows []Row) map[int64]Row {
	index := map[int64]Row{}
	for _, row := range rows {
		index[row.ID] = row
	}
	return maps.Clone(index)
}
