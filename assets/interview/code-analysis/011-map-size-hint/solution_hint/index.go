package solution_hint

type Row struct {
	ID   int64
	Name string
}

func IndexByID(rows []Row) map[int64]Row {
	index := make(map[int64]Row, len(rows))
	for _, row := range rows {
		index[row.ID] = row
	}
	return index
}
