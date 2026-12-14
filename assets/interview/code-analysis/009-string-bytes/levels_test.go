package stringbytes_test

import (
	"testing"

	"nerzal.github.io/interview/code-analysis/009-string-bytes/problem"
	"nerzal.github.io/interview/code-analysis/009-string-bytes/solution_bytes"
	"nerzal.github.io/interview/code-analysis/009-string-bytes/solution_exact"
	"nerzal.github.io/interview/code-analysis/009-string-bytes/solution_lowerlevel"
)

func testFields(count int) [][]byte {
	spellings := []string{"ERROR", "error", "Error", "WARN", "warn", "INFO", "info", "DEBUG"}
	fields := make([][]byte, count)
	for index := range fields {
		fields[index] = []byte(spellings[index%len(spellings)])
	}
	return fields
}

func TestSolutionsMatchProblem(t *testing.T) {
	fields := testFields(1000)
	want := problem.CountLevel(fields, "Error")
	if got := solution_bytes.CountLevel(fields, "Error"); got != want {
		t.Fatalf("bytes: got %d want %d", got, want)
	}
	if got := solution_lowerlevel.CountLevel(fields, "Error"); got != want {
		t.Fatalf("lowerlevel: got %d want %d", got, want)
	}
}

// bytes.Equal is case sensitive, so it silently drops "ERROR" and "error".
func TestExactMissesOtherSpellings(t *testing.T) {
	fields := testFields(1000)
	if solution_exact.CountLevel(fields, "Error") >= problem.CountLevel(fields, "Error") {
		t.Fatal("exact comparison should find fewer matches")
	}
}

func BenchmarkCountLevel(b *testing.B) {
	fields := testFields(10000)
	for name, run := range map[string]func([][]byte, string) int{
		"problem":             problem.CountLevel,
		"solution_bytes":      solution_bytes.CountLevel,
		"solution_lowerlevel": solution_lowerlevel.CountLevel,
		"solution_exact":      solution_exact.CountLevel,
	} {
		b.Run(name, func(b *testing.B) {
			for b.Loop() {
				run(fields, "Error")
			}
		})
	}
}
