package bigstructcopy_test

import (
	"testing"

	"nerzal.github.io/interview/code-analysis/019-big-struct-copy/problem"
	"nerzal.github.io/interview/code-analysis/019-big-struct-copy/solution_index"
	"nerzal.github.io/interview/code-analysis/019-big-struct-copy/solution_pointers"
)

func testRecords(count int) []problem.Record {
	records := make([]problem.Record, count)
	for position := range records {
		records[position] = problem.Record{ID: uint64(position), Flags: uint64(position) * 31}
		for sample := range records[position].Samples {
			records[position].Samples[sample] = uint64(position*sample) + 3
		}
	}
	return records
}

func TestRecordIs256Bytes(t *testing.T) {
	if size := len(problem.Record{}.Samples)*8 + 16; size != 256 {
		t.Fatalf("record is %d bytes", size)
	}
}

func TestSolutionsMatchProblem(t *testing.T) {
	records := testRecords(1000)
	want := problem.TotalScore(records)
	indexRecords := make([]solution_index.Record, len(records))
	pointerRecords := make([]*solution_pointers.Record, len(records))
	for position, record := range records {
		indexRecords[position] = solution_index.Record(record)
		converted := solution_pointers.Record(record)
		pointerRecords[position] = &converted
	}
	if got := solution_index.TotalScore(indexRecords); got != want {
		t.Fatalf("index: got %d, want %d", got, want)
	}
	if got := solution_pointers.TotalScore(pointerRecords); got != want {
		t.Fatalf("pointers: got %d, want %d", got, want)
	}
}

func BenchmarkScore(b *testing.B) {
	records := testRecords(10000)
	indexRecords := make([]solution_index.Record, len(records))
	pointerRecords := make([]*solution_pointers.Record, len(records))
	for position, record := range records {
		indexRecords[position] = solution_index.Record(record)
		converted := solution_pointers.Record(record)
		pointerRecords[position] = &converted
	}
	b.Run("problem", func(b *testing.B) {
		for b.Loop() {
			problem.TotalScore(records)
		}
	})
	b.Run("solution_index", func(b *testing.B) {
		for b.Loop() {
			solution_index.TotalScore(indexRecords)
		}
	})
	b.Run("solution_pointers", func(b *testing.B) {
		for b.Loop() {
			solution_pointers.TotalScore(pointerRecords)
		}
	})
}
