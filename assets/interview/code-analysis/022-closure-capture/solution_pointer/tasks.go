package solution_pointer

type Row struct {
	ID       int64
	Amount   int64
	Quantity int64
	Customer [32]byte
	Note     [64]byte
}

type Task func() int64

// BuildTasks captures a pointer into the caller's slice instead of a copy.
func BuildTasks(rows []Row) []Task {
	tasks := make([]Task, 0, len(rows))
	for index := range rows {
		row := &rows[index]
		tasks = append(tasks, func() int64 { return row.Amount * row.Quantity })
	}
	return tasks
}
