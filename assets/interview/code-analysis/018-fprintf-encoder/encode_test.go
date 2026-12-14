package fprintfencoder_test

import (
	"bytes"
	"fmt"
	"testing"

	"nerzal.github.io/interview/code-analysis/018-fprintf-encoder/problem"
	"nerzal.github.io/interview/code-analysis/018-fprintf-encoder/solution_append"
	"nerzal.github.io/interview/code-analysis/018-fprintf-encoder/solution_floatfixed"
	"nerzal.github.io/interview/code-analysis/018-fprintf-encoder/solution_perrow"
)

// Includes tiny and huge values so the %g exponent form is exercised.
func testRows(count int) []problem.Row {
	rows := make([]problem.Row, count)
	for position := range rows {
		value := float64(position) * 0.731
		switch position % 7 {
		case 3:
			value *= 1e-9
		case 5:
			value *= 1e12
		}
		rows[position] = problem.Row{ID: int64(position) * 104729, Name: fmt.Sprintf("sensor-%d", position%50), Value: value}
	}
	return rows
}

func convert[T ~struct {
	ID    int64
	Name  string
	Value float64
}](rows []problem.Row) []T {
	converted := make([]T, len(rows))
	for position, row := range rows {
		converted[position] = T(row)
	}
	return converted
}

func TestSolutionsMatchProblem(t *testing.T) {
	rows := testRows(3000)
	want := problem.EncodeRows(rows)
	if got := solution_append.EncodeRows(convert[solution_append.Row](rows)); !bytes.Equal(got, want) {
		t.Fatal("append differs")
	}
	if got := solution_perrow.EncodeRows(convert[solution_perrow.Row](rows)); !bytes.Equal(got, want) {
		t.Fatal("perrow differs")
	}
}

// Fixed three decimals look tidy but change the output of every non-trivial value.
func TestFixedDecimalsChangeOutput(t *testing.T) {
	rows := testRows(3000)
	if bytes.Equal(solution_floatfixed.EncodeRows(convert[solution_floatfixed.Row](rows)), problem.EncodeRows(rows)) {
		t.Fatal("floatfixed must differ")
	}
}

func BenchmarkEncode(b *testing.B) {
	rows := testRows(10000)
	appendRows := convert[solution_append.Row](rows)
	perRowRows := convert[solution_perrow.Row](rows)
	fixedRows := convert[solution_floatfixed.Row](rows)
	b.Run("problem", func(b *testing.B) {
		for b.Loop() {
			problem.EncodeRows(rows)
		}
	})
	b.Run("solution_append", func(b *testing.B) {
		for b.Loop() {
			solution_append.EncodeRows(appendRows)
		}
	})
	b.Run("solution_perrow", func(b *testing.B) {
		for b.Loop() {
			solution_perrow.EncodeRows(perRowRows)
		}
	})
	b.Run("solution_floatfixed", func(b *testing.B) {
		for b.Loop() {
			solution_floatfixed.EncodeRows(fixedRows)
		}
	})
}
