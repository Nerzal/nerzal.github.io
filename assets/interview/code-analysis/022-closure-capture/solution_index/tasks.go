package solution_index

type Row struct {
	ID       int64
	Amount   int64
	Quantity int64
	Customer [32]byte
	Note     [64]byte
}

// Task computes the cell for one row index.
type Task func(index int) int64

// BuildTask returns one closure for all rows; the row index is an argument.
func BuildTask(rows []Row) Task {
	return func(index int) int64 { return rows[index].Amount * rows[index].Quantity }
}
