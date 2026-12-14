package solution_fields

type Row struct {
	ID       int64
	Amount   int64
	Quantity int64
	Customer [32]byte
	Note     [64]byte
}

type Task func() int64

// BuildTasks captures only the two int64 values the task needs, not the whole row.
func BuildTasks(rows []Row) []Task {
	tasks := make([]Task, 0, len(rows))
	for _, row := range rows {
		amount, quantity := row.Amount, row.Quantity
		tasks = append(tasks, func() int64 { return amount * quantity })
	}
	return tasks
}
