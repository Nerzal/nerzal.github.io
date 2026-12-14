package regexpforprefix_test

import (
	"fmt"
	"testing"

	"nerzal.github.io/interview/code-analysis/013-regexp-for-prefix/problem"
	"nerzal.github.io/interview/code-analysis/013-regexp-for-prefix/solution_contains"
	"nerzal.github.io/interview/code-analysis/013-regexp-for-prefix/solution_cut"
	"nerzal.github.io/interview/code-analysis/013-regexp-for-prefix/solution_strings"
)

func testNames(count int) []string {
	names := make([]string, 0, count)
	for position := range count {
		switch position % 4 {
		case 0:
			names = append(names, fmt.Sprintf("system.table_%d", position))
		case 1:
			names = append(names, fmt.Sprintf("events_%d_tmp", position))
		default:
			names = append(names, fmt.Sprintf("analytics.events_%d", position))
		}
	}
	return names
}

func TestSolutionsMatchProblem(t *testing.T) {
	names := testNames(1000)
	want := problem.CountVisible(names)
	if got := solution_strings.CountVisible(names); got != want {
		t.Fatalf("strings: got %d, want %d", got, want)
	}
	if got := solution_cut.CountVisible(names); got != want {
		t.Fatalf("cut: got %d, want %d", got, want)
	}
}

// Contains matches anywhere in the name, the regexp only at the start and end.
func TestContainsHidesTooMuch(t *testing.T) {
	names := []string{"analytics.system.logs", "analytics.my_tmp_data", "system.logs"}
	if problem.CountVisible(names) != 2 || solution_contains.CountVisible(names) != 0 {
		t.Fatal("contains must hide names that the regexp keeps")
	}
}

func BenchmarkCount(b *testing.B) {
	names := testNames(10000)
	b.Run("problem", func(b *testing.B) {
		for b.Loop() {
			problem.CountVisible(names)
		}
	})
	b.Run("solution_strings", func(b *testing.B) {
		for b.Loop() {
			solution_strings.CountVisible(names)
		}
	})
	b.Run("solution_cut", func(b *testing.B) {
		for b.Loop() {
			solution_cut.CountVisible(names)
		}
	})
	b.Run("solution_contains", func(b *testing.B) {
		for b.Loop() {
			solution_contains.CountVisible(names)
		}
	})
}
