package closurecapture_test

import (
	"testing"

	"nerzal.github.io/interview/code-analysis/022-closure-capture/problem"
	"nerzal.github.io/interview/code-analysis/022-closure-capture/solution_fields"
	"nerzal.github.io/interview/code-analysis/022-closure-capture/solution_index"
	"nerzal.github.io/interview/code-analysis/022-closure-capture/solution_pointer"
)

const rowCount = 1000

func problemRows() []problem.Row {
	rows := make([]problem.Row, rowCount)
	for index := range rows {
		rows[index] = problem.Row{ID: int64(index), Amount: int64(index + 1), Quantity: int64(index%7 + 1)}
	}
	return rows
}

func convert[T ~struct {
	ID       int64
	Amount   int64
	Quantity int64
	Customer [32]byte
	Note     [64]byte
}](rows []problem.Row) []T {
	result := make([]T, len(rows))
	for index, row := range rows {
		result[index] = T(row)
	}
	return result
}

func runAll(tasks []problem.Task) int64 {
	var total int64
	for _, task := range tasks {
		total += task()
	}
	return total
}

func TestAllVariantsComputeTheSameTotal(t *testing.T) {
	rows := problemRows()
	want := runAll(problem.BuildTasks(rows))

	var got int64
	for _, task := range solution_fields.BuildTasks(convert[solution_fields.Row](rows)) {
		got += task()
	}
	if got != want {
		t.Fatalf("fields: got %d want %d", got, want)
	}

	got = 0
	task := solution_index.BuildTask(convert[solution_index.Row](rows))
	for index := range rows {
		got += task(index)
	}
	if got != want {
		t.Fatalf("index: got %d want %d", got, want)
	}

	got = 0
	for _, task := range solution_pointer.BuildTasks(convert[solution_pointer.Row](rows)) {
		got += task()
	}
	if got != want {
		t.Fatalf("pointer: got %d want %d", got, want)
	}
}

// The pointer variant sees later writes to the caller's rows; the copying variants do not.
func TestPointerCaptureSeesLaterMutation(t *testing.T) {
	rows := problemRows()
	before := runAll(problem.BuildTasks(rows))

	copied := problem.BuildTasks(rows)
	pointerRows := convert[solution_pointer.Row](rows)
	aliased := solution_pointer.BuildTasks(pointerRows)

	rows[0].Amount += 1000
	pointerRows[0].Amount += 1000

	if got := runAll(copied); got != before {
		t.Fatalf("copying variant changed: %d, want %d", got, before)
	}
	var after int64
	for _, task := range aliased {
		after += task()
	}
	if after == before {
		t.Fatal("pointer variant did not see the mutation")
	}
}

func BenchmarkBuildAndRun(b *testing.B) {
	rows := problemRows()
	b.Run("problem", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			runAll(problem.BuildTasks(rows))
		}
	})
	b.Run("solution_index", func(b *testing.B) {
		b.ReportAllocs()
		converted := convert[solution_index.Row](rows)
		for b.Loop() {
			task := solution_index.BuildTask(converted)
			var total int64
			for index := range converted {
				total += task(index)
			}
			_ = total
		}
	})
	b.Run("solution_fields", func(b *testing.B) {
		b.ReportAllocs()
		converted := convert[solution_fields.Row](rows)
		for b.Loop() {
			var total int64
			for _, task := range solution_fields.BuildTasks(converted) {
				total += task()
			}
			_ = total
		}
	})
	b.Run("solution_pointer", func(b *testing.B) {
		b.ReportAllocs()
		converted := convert[solution_pointer.Row](rows)
		for b.Loop() {
			var total int64
			for _, task := range solution_pointer.BuildTasks(converted) {
				total += task()
			}
			_ = total
		}
	})
}
