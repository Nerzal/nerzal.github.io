package unbufferedwrites_test

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"nerzal.github.io/interview/code-analysis/017-unbuffered-writes/problem"
	"nerzal.github.io/interview/code-analysis/017-unbuffered-writes/solution_bufio"
	"nerzal.github.io/interview/code-analysis/017-unbuffered-writes/solution_noflush"
	"nerzal.github.io/interview/code-analysis/017-unbuffered-writes/solution_perrow"
)

func testRows(count int) []problem.Row {
	rows := make([]problem.Row, count)
	for position := range rows {
		rows[position] = problem.Row{ID: int64(position) * 104729, Name: fmt.Sprintf("sensor-%d", position%50), Value: float64(position) * 0.731}
	}
	return rows
}

func writeFile(t testing.TB, directory string, write func(*os.File) error) []byte {
	path := filepath.Join(directory, "rows.csv")
	file, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := write(file); err != nil {
		t.Fatal(err)
	}
	if err := file.Close(); err != nil {
		t.Fatal(err)
	}
	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return content
}

func TestSolutionsMatchProblem(t *testing.T) {
	rows := testRows(3000)
	want := writeFile(t, t.TempDir(), func(file *os.File) error { return problem.WriteRows(file, rows) })
	bufioRows := make([]solution_bufio.Row, len(rows))
	perRowRows := make([]solution_perrow.Row, len(rows))
	for position, row := range rows {
		bufioRows[position] = solution_bufio.Row(row)
		perRowRows[position] = solution_perrow.Row(row)
	}
	if got := writeFile(t, t.TempDir(), func(file *os.File) error { return solution_bufio.WriteRows(file, bufioRows) }); !bytes.Equal(got, want) {
		t.Fatal("bufio differs")
	}
	if got := writeFile(t, t.TempDir(), func(file *os.File) error { return solution_perrow.WriteRows(file, perRowRows) }); !bytes.Equal(got, want) {
		t.Fatal("perrow differs")
	}
}

// Without Flush the last partial buffer never reaches the file and no error is reported.
func TestNoFlushLosesTail(t *testing.T) {
	rows := testRows(3000)
	want := writeFile(t, t.TempDir(), func(file *os.File) error { return problem.WriteRows(file, rows) })
	lostRows := make([]solution_noflush.Row, len(rows))
	for position, row := range rows {
		lostRows[position] = solution_noflush.Row(row)
	}
	got := writeFile(t, t.TempDir(), func(file *os.File) error { return solution_noflush.WriteRows(file, lostRows) })
	if len(got) >= len(want) || !bytes.HasPrefix(want, got) {
		t.Fatalf("expected a truncated file: got %d of %d bytes", len(got), len(want))
	}
}

func BenchmarkWrite(b *testing.B) {
	rows := testRows(2000)
	bufioRows := make([]solution_bufio.Row, len(rows))
	perRowRows := make([]solution_perrow.Row, len(rows))
	for position, row := range rows {
		bufioRows[position] = solution_bufio.Row(row)
		perRowRows[position] = solution_perrow.Row(row)
	}
	run := func(name string, write func(*os.File) error) {
		b.Run(name, func(b *testing.B) {
			directory := b.TempDir()
			for b.Loop() {
				writeFile(b, directory, write)
			}
		})
	}
	run("problem", func(file *os.File) error { return problem.WriteRows(file, rows) })
	run("solution_bufio", func(file *os.File) error { return solution_bufio.WriteRows(file, bufioRows) })
	run("solution_perrow", func(file *os.File) error { return solution_perrow.WriteRows(file, perRowRows) })
}
