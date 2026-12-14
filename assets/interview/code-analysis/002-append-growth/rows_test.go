package appendgrowth_test

import (
	"testing"

	"nerzal.github.io/interview/code-analysis/002-append-growth/problem"
	"nerzal.github.io/interview/code-analysis/002-append-growth/solution_grow"
	"nerzal.github.io/interview/code-analysis/002-append-growth/solution_index"
	"nerzal.github.io/interview/code-analysis/002-append-growth/solution_overwrite"
)

func testInput(count int) ([]int64, []float64) {
	ids := make([]int64, count)
	values := make([]float64, count)
	for index := range ids {
		ids[index] = int64(index) * 7919
		values[index] = float64(index) * 1.37
	}
	return ids, values
}

func TestSolutionsMatchProblem(t *testing.T) {
	for _, count := range []int{0, 1, 50, 1000} {
		ids, values := testInput(count)
		want := problem.BuildRows(ids, values)
		grow := solution_grow.BuildRows(ids, values)
		index := solution_index.BuildRows(ids, values)
		if len(grow) != len(want) || len(index) != len(want) {
			t.Fatalf("length differs for %d rows", count)
		}
		for position := range want {
			if grow[position].ID != want[position].ID || grow[position].Value != want[position].Value ||
				index[position].ID != want[position].ID || index[position].Value != want[position].Value {
				t.Fatalf("row %d differs for %d rows", position, count)
			}
		}
	}
}

// make with a length followed by append leaves count empty rows at the front.
func TestOverwriteReturnsEmptyRowsFirst(t *testing.T) {
	ids, values := testInput(10)
	rows := solution_overwrite.BuildRows(ids, values)
	if len(rows) != 20 || rows[0].ID != "" || rows[10].ID != "0" {
		t.Fatalf("unexpected result: %d rows, first %+v", len(rows), rows[0])
	}
}

func BenchmarkRows(b *testing.B) {
	ids, values := testInput(10000)
	b.Run("problem", func(b *testing.B) {
		for b.Loop() {
			problem.BuildRows(ids, values)
		}
	})
	b.Run("solution_grow", func(b *testing.B) {
		for b.Loop() {
			solution_grow.BuildRows(ids, values)
		}
	})
	b.Run("solution_index", func(b *testing.B) {
		for b.Loop() {
			solution_index.BuildRows(ids, values)
		}
	})
	b.Run("solution_overwrite", func(b *testing.B) {
		for b.Loop() {
			solution_overwrite.BuildRows(ids, values)
		}
	})
}
