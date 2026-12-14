package bufferreuse_test

import (
	"fmt"
	"testing"

	"nerzal.github.io/interview/code-analysis/004-buffer-reuse/problem"
	"nerzal.github.io/interview/code-analysis/004-buffer-reuse/solution_nopreset"
	"nerzal.github.io/interview/code-analysis/004-buffer-reuse/solution_pool"
	"nerzal.github.io/interview/code-analysis/004-buffer-reuse/solution_reuse"
)

func testRows(count int) []problem.Row {
	rows := make([]problem.Row, count)
	for index := range rows {
		rows[index] = problem.Row{ID: uint64(index) * 104729, Name: fmt.Sprintf("sensor-%d", index%50), Value: float64(index) * 0.731}
	}
	return rows
}

func collect(encode func(sink func([]byte))) []string {
	var lines []string
	encode(func(line []byte) { lines = append(lines, string(line)) })
	return lines
}

func equal(left, right []string) bool {
	if len(left) != len(right) {
		return false
	}
	for index := range left {
		if left[index] != right[index] {
			return false
		}
	}
	return true
}

func TestSolutionsMatchProblem(t *testing.T) {
	rows := testRows(200)
	want := collect(func(sink func([]byte)) { problem.EncodeRows(rows, sink) })
	reuseRows := make([]solution_reuse.Row, len(rows))
	poolRows := make([]solution_pool.Row, len(rows))
	nopresetRows := make([]solution_nopreset.Row, len(rows))
	for index, row := range rows {
		reuseRows[index] = solution_reuse.Row(row)
		poolRows[index] = solution_pool.Row(row)
		nopresetRows[index] = solution_nopreset.Row(row)
	}
	if got := collect(func(sink func([]byte)) { solution_reuse.EncodeRows(reuseRows, sink) }); !equal(got, want) {
		t.Fatal("reuse differs")
	}
	for range 3 {
		if got := collect(func(sink func([]byte)) { solution_pool.EncodeRows(poolRows, sink) }); !equal(got, want) {
			t.Fatal("pool differs")
		}
	}
	if got := collect(func(sink func([]byte)) { solution_nopreset.EncodeRows(nopresetRows, sink) }); equal(got, want) {
		t.Fatal("nopreset must produce lines that keep growing")
	}
}

func BenchmarkEncode(b *testing.B) {
	rows := testRows(10000)
	reuseRows := make([]solution_reuse.Row, len(rows))
	poolRows := make([]solution_pool.Row, len(rows))
	nopresetRows := make([]solution_nopreset.Row, len(rows))
	for index, row := range rows {
		reuseRows[index] = solution_reuse.Row(row)
		poolRows[index] = solution_pool.Row(row)
		nopresetRows[index] = solution_nopreset.Row(row)
	}
	total := 0
	sink := func(line []byte) { total += len(line) }
	b.Run("problem", func(b *testing.B) {
		for b.Loop() {
			problem.EncodeRows(rows, sink)
		}
	})
	b.Run("solution_reuse", func(b *testing.B) {
		for b.Loop() {
			solution_reuse.EncodeRows(reuseRows, sink)
		}
	})
	b.Run("solution_pool", func(b *testing.B) {
		for b.Loop() {
			solution_pool.EncodeRows(poolRows, sink)
		}
	})
	b.Run("solution_nopreset", func(b *testing.B) {
		for b.Loop() {
			solution_nopreset.EncodeRows(nopresetRows, sink)
		}
	})
	_ = total
}
