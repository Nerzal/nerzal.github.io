package parsepercall_test

import (
	"testing"

	"nerzal.github.io/interview/code-analysis/014-parse-per-call/problem"
	"nerzal.github.io/interview/code-analysis/014-parse-per-call/solution_decoder"
	"nerzal.github.io/interview/code-analysis/014-parse-per-call/solution_once"
	"nerzal.github.io/interview/code-analysis/014-parse-per-call/solution_var"
)

var limitNames = []string{"max_rows", "max_columns", "max_query_seconds", "max_insert_batch", "max_connections", "unknown"}

func TestSolutionsMatchProblem(t *testing.T) {
	for _, name := range limitNames {
		want, _ := problem.Limit(name)
		for label, limit := range map[string]func(string) (int, error){
			"var": solution_var.Limit, "once": solution_once.Limit, "decoder": solution_decoder.Limit,
		} {
			if got, err := limit(name); err != nil || got != want {
				t.Fatalf("%s(%q) = %d, %v; want %d", label, name, got, err, want)
			}
		}
	}
}

func BenchmarkLimit(b *testing.B) {
	run := func(name string, limit func(string) (int, error)) {
		b.Run(name, func(b *testing.B) {
			for b.Loop() {
				limit("max_connections")
			}
		})
	}
	run("problem", problem.Limit)
	run("solution_var", solution_var.Limit)
	run("solution_once", solution_once.Limit)
	run("solution_decoder", solution_decoder.Limit)
}
