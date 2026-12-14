package compositekey_test

import (
	"fmt"
	"testing"

	"nerzal.github.io/interview/code-analysis/005-composite-key/problem"
	"nerzal.github.io/interview/code-analysis/005-composite-key/solution_hash"
	"nerzal.github.io/interview/code-analysis/005-composite-key/solution_nested"
	"nerzal.github.io/interview/code-analysis/005-composite-key/solution_struct"
)

type total interface {
	Total(tenants, metrics []string) float64
}

func labels(prefix string, count int) []string {
	result := make([]string, count)
	for index := range result {
		result[index] = fmt.Sprintf("%s-%04d-eu-central-production", prefix, index)
	}
	return result
}

func TestSolutionsMatchProblem(t *testing.T) {
	tenants, metrics := labels("tenant", 20), labels("http_requests_total", 20)
	want := problem.NewRegistry(tenants, metrics).Total(tenants, metrics)
	for name, registry := range map[string]total{
		"struct": solution_struct.NewRegistry(tenants, metrics),
		"nested": solution_nested.NewRegistry(tenants, metrics),
		"hash":   solution_hash.NewRegistry(tenants, metrics),
	} {
		if got := registry.Total(tenants, metrics); got != want {
			t.Fatalf("%s: got %v want %v", name, got, want)
		}
	}
}

// The ":" separator is ambiguous: ("a:b", "c") and ("a", "b:c") build the same key.
func TestProblemKeyCollides(t *testing.T) {
	registry := problem.NewRegistry([]string{"a:b", "a"}, []string{"c", "b:c"})
	if registry.Total([]string{"a:b"}, []string{"c"}) != registry.Total([]string{"a"}, []string{"b:c"}) {
		t.Fatal("expected the two lookups to collide")
	}
}

func BenchmarkTotal(b *testing.B) {
	tenants, metrics := labels("tenant", 50), labels("http_requests_total", 50)
	for name, registry := range map[string]total{
		"problem":         problem.NewRegistry(tenants, metrics),
		"solution_struct": solution_struct.NewRegistry(tenants, metrics),
		"solution_nested": solution_nested.NewRegistry(tenants, metrics),
		"solution_hash":   solution_hash.NewRegistry(tenants, metrics),
	} {
		b.Run(name, func(b *testing.B) {
			for b.Loop() {
				registry.Total(tenants, metrics)
			}
		})
	}
}
