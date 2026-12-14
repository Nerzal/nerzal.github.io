package solution_index

type Record struct {
	ID      uint64
	Flags   uint64
	Samples [30]uint64
}

func Score(record *Record) uint64 {
	total := record.ID
	for _, sample := range record.Samples {
		total += sample ^ record.Flags
	}
	return total
}

func TotalScore(records []Record) uint64 {
	var total uint64
	for index := range records {
		total += Score(&records[index])
	}
	return total
}
