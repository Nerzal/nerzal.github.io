package mapsizehint_test

import (
	"fmt"
	"testing"

	"nerzal.github.io/interview/code-analysis/011-map-size-hint/problem"
	"nerzal.github.io/interview/code-analysis/011-map-size-hint/solution_clone"
	"nerzal.github.io/interview/code-analysis/011-map-size-hint/solution_hint"
)

func testRows(count int) []problem.Row {
	rows := make([]problem.Row, count)
	for position := range rows {
		rows[position] = problem.Row{ID: int64(position) * 104729, Name: fmt.Sprintf("sensor-%d", position)}
	}
	return rows
}

func TestSolutionsMatchProblem(t *testing.T) {
	for _, count := range []int{0, 1, 50, 5000} {
		rows := testRows(count)
		want := problem.IndexByID(rows)
		hintRows := make([]solution_hint.Row, count)
		cloneRows := make([]solution_clone.Row, count)
		for position, row := range rows {
			hintRows[position] = solution_hint.Row(row)
			cloneRows[position] = solution_clone.Row(row)
		}
		hinted := solution_hint.IndexByID(hintRows)
		cloned := solution_clone.IndexByID(cloneRows)
		if len(hinted) != len(want) || len(cloned) != len(want) {
			t.Fatalf("length differs for %d rows", count)
		}
		for key, row := range want {
			if hinted[key].Name != row.Name || cloned[key].Name != row.Name {
				t.Fatalf("row %d differs for %d rows", key, count)
			}
		}
	}
}

func BenchmarkIndex(b *testing.B) {
	rows := testRows(10000)
	hintRows := make([]solution_hint.Row, len(rows))
	cloneRows := make([]solution_clone.Row, len(rows))
	for position, row := range rows {
		hintRows[position] = solution_hint.Row(row)
		cloneRows[position] = solution_clone.Row(row)
	}
	b.Run("problem", func(b *testing.B) {
		for b.Loop() {
			problem.IndexByID(rows)
		}
	})
	b.Run("solution_hint", func(b *testing.B) {
		for b.Loop() {
			solution_hint.IndexByID(hintRows)
		}
	})
	b.Run("solution_clone", func(b *testing.B) {
		for b.Loop() {
			solution_clone.IndexByID(cloneRows)
		}
	})
}
