package lockscope_test

import (
	"fmt"
	"sync"
	"testing"

	"nerzal.github.io/interview/code-analysis/003-lock-scope/problem"
	"nerzal.github.io/interview/code-analysis/003-lock-scope/solution_narrow"
	"nerzal.github.io/interview/code-analysis/003-lock-scope/solution_rwmutex"
	"nerzal.github.io/interview/code-analysis/003-lock-scope/solution_shards"
)

type recorder interface{ Record(name string) string }

func names(count int) []string {
	result := make([]string, count)
	for index := range result {
		result[index] = fmt.Sprintf("metric_%d", index)
	}
	return result
}

func implementations() map[string]func() recorder {
	return map[string]func() recorder{
		"problem":          func() recorder { return problem.NewCounter() },
		"solution_narrow":  func() recorder { return solution_narrow.NewCounter() },
		"solution_shards":  func() recorder { return solution_shards.NewCounter() },
		"solution_rwmutex": func() recorder { return solution_rwmutex.NewCounter() },
	}
}

func TestSequentialOutputIsIdentical(t *testing.T) {
	keys := names(5)
	want := problem.NewCounter()
	for name, create := range implementations() {
		counter := create()
		for round := range 20 {
			for _, key := range keys {
				if got, expected := counter.Record(key), want.Record(key); got != expected && name != "problem" {
					t.Fatalf("%s round %d: got %q want %q", name, round, got, expected)
				}
			}
		}
		want = problem.NewCounter()
	}
}

// Every concurrent call must see its own count: no lost updates.
func TestConcurrentCountsAreUnique(t *testing.T) {
	for name, create := range implementations() {
		counter := create()
		var group sync.WaitGroup
		results := make(chan string, 8000)
		for range 8 {
			group.Go(func() {
				for range 1000 {
					results <- counter.Record("shared")
				}
			})
		}
		group.Wait()
		close(results)
		seen := map[string]bool{}
		for line := range results {
			seen[line] = true
		}
		if len(seen) != 8000 {
			t.Fatalf("%s: %d distinct lines, want 8000", name, len(seen))
		}
	}
}

func BenchmarkRecord(b *testing.B) {
	keys := names(64)
	for name, create := range implementations() {
		b.Run(name, func(b *testing.B) {
			counter := create()
			b.RunParallel(func(pb *testing.PB) {
				index := 0
				for pb.Next() {
					counter.Record(keys[index%len(keys)])
					index++
				}
			})
		})
	}
}
