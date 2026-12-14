package mapiterationalloc_test

import (
	"fmt"
	"slices"
	"testing"

	"nerzal.github.io/interview/code-analysis/029-map-iteration-alloc/problem"
	"nerzal.github.io/interview/code-analysis/029-map-iteration-alloc/solution_cached"
	"nerzal.github.io/interview/code-analysis/029-map-iteration-alloc/solution_sorted"
	"nerzal.github.io/interview/code-analysis/029-map-iteration-alloc/solution_stale"
)

type line struct {
	key   string
	count int
}

type counter interface {
	Add(key string)
}

type variant struct {
	counter  counter
	snapshot func() []line
}

func variants() map[string]variant {
	original := problem.New()
	sorted := solution_sorted.New()
	cached := solution_cached.New()
	stale := solution_stale.New()
	return map[string]variant{
		"problem": {original, func() []line {
			var result []line
			for _, entry := range original.Snapshot() {
				result = append(result, line{entry.Key, entry.Count})
			}
			return result
		}},
		"solution_sorted": {sorted, func() []line {
			var result []line
			for _, entry := range sorted.Snapshot() {
				result = append(result, line{entry.Key, entry.Count})
			}
			return result
		}},
		"solution_cached": {cached, func() []line {
			var result []line
			for _, entry := range cached.Snapshot() {
				result = append(result, line{entry.Key, entry.Count})
			}
			return result
		}},
		"solution_stale": {stale, func() []line {
			var result []line
			for _, entry := range stale.Snapshot() {
				result = append(result, line{entry.Key, entry.Count})
			}
			return result
		}},
	}
}

func key(index int) string { return fmt.Sprintf("label-%05d", index*7919%100000) }

func TestSnapshotsMatch(t *testing.T) {
	for name, current := range variants() {
		for index := range 300 {
			current.counter.Add(key(index))
			current.counter.Add(key(index % 40))
		}
		got := current.snapshot()
		want := variants()["problem"]
		for index := range 300 {
			want.counter.Add(key(index))
			want.counter.Add(key(index % 40))
		}
		if !slices.Equal(got, want.snapshot()) {
			t.Fatalf("%s: snapshot differs from the original", name)
		}
	}
}

// A key that appears after the first Snapshot must show up in the next one.
func TestNewKeyAfterSnapshot(t *testing.T) {
	for name, current := range variants() {
		current.counter.Add("a")
		current.snapshot()
		current.counter.Add("b")
		stale := len(current.snapshot()) != 2
		if stale != (name == "solution_stale") {
			t.Fatalf("%s: stale=%v", name, stale)
		}
	}
}

func BenchmarkSnapshot(b *testing.B) {
	const keys = 5000
	b.Run("problem", func(b *testing.B) {
		current := problem.New()
		for index := range keys {
			current.Add(key(index))
		}
		b.ReportAllocs()
		for b.Loop() {
			current.Snapshot()
		}
	})
	b.Run("solution_sorted", func(b *testing.B) {
		current := solution_sorted.New()
		for index := range keys {
			current.Add(key(index))
		}
		b.ReportAllocs()
		for b.Loop() {
			current.Snapshot()
		}
	})
	b.Run("solution_cached", func(b *testing.B) {
		current := solution_cached.New()
		for index := range keys {
			current.Add(key(index))
		}
		b.ReportAllocs()
		for b.Loop() {
			current.Snapshot()
		}
	})
	b.Run("solution_stale", func(b *testing.B) {
		current := solution_stale.New()
		for index := range keys {
			current.Add(key(index))
		}
		b.ReportAllocs()
		for b.Loop() {
			current.Snapshot()
		}
	})
}

// Writes are the other half of the trade-off: Add on existing keys, 5,000 keys.
func BenchmarkAddExisting(b *testing.B) {
	const keys = 5000
	labels := make([]string, keys)
	for index := range labels {
		labels[index] = key(index)
	}
	b.Run("problem", func(b *testing.B) {
		current := problem.New()
		for index := range keys {
			current.Add(labels[index])
		}
		for i := 0; b.Loop(); i++ {
			current.Add(labels[i%keys])
		}
	})
	b.Run("solution_sorted", func(b *testing.B) {
		current := solution_sorted.New()
		for index := range keys {
			current.Add(labels[index])
		}
		for i := 0; b.Loop(); i++ {
			current.Add(labels[i%keys])
		}
	})
	b.Run("solution_cached", func(b *testing.B) {
		current := solution_cached.New()
		for index := range keys {
			current.Add(labels[index])
		}
		for i := 0; b.Loop(); i++ {
			current.Add(labels[i%keys])
		}
	})
}
