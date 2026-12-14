package problem

type Row struct {
	ID       int64
	Amount   int64
	Quantity int64
	Customer [32]byte
	Note     [64]byte
}

// Task computes one lazy cell of the result column.
type Task func() int64

// BuildTasks returns one task per row. The caller runs them later.
func BuildTasks(rows []Row) []Task {
	tasks := make([]Task, 0, len(rows))
	for _, row := range rows {
		tasks = append(tasks, func() int64 { return row.Amount * row.Quantity })
	}
	return tasks
}
