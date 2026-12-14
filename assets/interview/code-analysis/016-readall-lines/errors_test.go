package readalllines_test

import (
	"bytes"
	"fmt"
	"strings"
	"testing"

	"nerzal.github.io/interview/code-analysis/016-readall-lines/problem"
	"nerzal.github.io/interview/code-analysis/016-readall-lines/solution_reader"
	"nerzal.github.io/interview/code-analysis/016-readall-lines/solution_scanner"
	"nerzal.github.io/interview/code-analysis/016-readall-lines/solution_unchecked"
)

func testLog(lines int) []byte {
	var log bytes.Buffer
	for position := range lines {
		level := "INFO"
		if position%10 == 0 {
			level = "ERROR"
		}
		fmt.Fprintf(&log, "%s 2026-12-14T10:00:%02d query %d finished in %d ms on node-%d\n", level, position%60, position, position%900, position%8)
	}
	return log.Bytes()
}

func TestSolutionsMatchProblem(t *testing.T) {
	for _, lines := range []int{0, 1, 99, 5000} {
		log := testLog(lines)
		want, _ := problem.CountErrors(bytes.NewReader(log))
		for name, count := range map[string]func(*bytes.Reader) (int, error){
			"scanner": func(input *bytes.Reader) (int, error) { return solution_scanner.CountErrors(input) },
			"reader":  func(input *bytes.Reader) (int, error) { return solution_reader.CountErrors(input) },
		} {
			if got, err := count(bytes.NewReader(log)); err != nil || got != want {
				t.Fatalf("%s: got %d, %v; want %d for %d lines", name, got, err, want, lines)
			}
		}
	}
}

// A line above the Scanner's default 64 KiB limit stops the scan. Without the Err check the count is silently too low.
func TestUncheckedScannerLosesLinesAfterLongLine(t *testing.T) {
	log := []byte("ERROR first\n" + strings.Repeat("x", 100_000) + "\nERROR after the long line\n")
	want, _ := problem.CountErrors(bytes.NewReader(log))
	got, err := solution_unchecked.CountErrors(bytes.NewReader(log))
	if err != nil || got != 1 || want != 2 {
		t.Fatalf("unchecked: got %d, %v; problem: %d", got, err, want)
	}
	if _, err := solution_scanner.CountErrors(bytes.NewReader(log)); err != nil {
		t.Fatalf("scanner with a raised limit must handle 100 KB lines: %v", err)
	}
}

func BenchmarkCount(b *testing.B) {
	log := testLog(100_000)
	b.Run("problem", func(b *testing.B) {
		for b.Loop() {
			problem.CountErrors(bytes.NewReader(log))
		}
	})
	b.Run("solution_scanner", func(b *testing.B) {
		for b.Loop() {
			solution_scanner.CountErrors(bytes.NewReader(log))
		}
	})
	b.Run("solution_reader", func(b *testing.B) {
		for b.Loop() {
			solution_reader.CountErrors(bytes.NewReader(log))
		}
	})
	b.Run("solution_unchecked", func(b *testing.B) {
		for b.Loop() {
			solution_unchecked.CountErrors(bytes.NewReader(log))
		}
	})
}
