package columnarany_test

import (
	"testing"

	"nerzal.github.io/interview/code-analysis/008-columnar-any/problem"
	"nerzal.github.io/interview/code-analysis/008-columnar-any/solution_generic"
	"nerzal.github.io/interview/code-analysis/008-columnar-any/solution_presized"
	"nerzal.github.io/interview/code-analysis/008-columnar-any/solution_typed"
)

const rowCount = 100_000

func value(index int) uint64 { return uint64(index)*2654435761 + 1000 }

func fillProblem() *problem.Column {
	column := &problem.Column{}
	for index := range rowCount {
		column.Append(value(index))
	}
	return column
}

func fillTyped() *solution_typed.Uint64Column {
	column := &solution_typed.Uint64Column{}
	for index := range rowCount {
		column.Append(value(index))
	}
	return column
}

func fillGeneric() *solution_generic.Column[uint64] {
	column := &solution_generic.Column[uint64]{}
	for index := range rowCount {
		column.Append(value(index))
	}
	return column
}

func fillPresized() *solution_presized.Column {
	column := solution_presized.NewColumn(rowCount)
	for index := range rowCount {
		column.Append(value(index))
	}
	return column
}

func TestSolutionsMatchProblem(t *testing.T) {
	want := fillProblem().SumUint64()
	if got := fillTyped().SumUint64(); got != want {
		t.Fatalf("typed: got %d want %d", got, want)
	}
	if got := solution_generic.SumUint64(fillGeneric()); got != want {
		t.Fatalf("generic: got %d want %d", got, want)
	}
	if got := fillPresized().SumUint64(); got != want {
		t.Fatalf("presized: got %d want %d", got, want)
	}
}

func BenchmarkBuild(b *testing.B) {
	b.Run("problem", func(b *testing.B) {
		for b.Loop() {
			fillProblem()
		}
	})
	b.Run("solution_typed", func(b *testing.B) {
		for b.Loop() {
			fillTyped()
		}
	})
	b.Run("solution_generic", func(b *testing.B) {
		for b.Loop() {
			fillGeneric()
		}
	})
	b.Run("solution_presized", func(b *testing.B) {
		for b.Loop() {
			fillPresized()
		}
	})
}

func BenchmarkSum(b *testing.B) {
	problemColumn, typedColumn, genericColumn, presizedColumn := fillProblem(), fillTyped(), fillGeneric(), fillPresized()
	b.Run("problem", func(b *testing.B) {
		for b.Loop() {
			problemColumn.SumUint64()
		}
	})
	b.Run("solution_typed", func(b *testing.B) {
		for b.Loop() {
			typedColumn.SumUint64()
		}
	})
	b.Run("solution_generic", func(b *testing.B) {
		for b.Loop() {
			solution_generic.SumUint64(genericColumn)
		}
	})
	b.Run("solution_presized", func(b *testing.B) {
		for b.Loop() {
			presizedColumn.SumUint64()
		}
	})
}
