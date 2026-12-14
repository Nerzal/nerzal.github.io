package pointerslices_test

import (
	"runtime"
	"testing"

	"nerzal.github.io/interview/code-analysis/006-pointer-slices/problem"
	"nerzal.github.io/interview/code-analysis/006-pointer-slices/solution_arena"
	"nerzal.github.io/interview/code-analysis/006-pointer-slices/solution_stackvar"
	"nerzal.github.io/interview/code-analysis/006-pointer-slices/solution_values"
)

func rawEvents(count int) []problem.Raw {
	source := make([]problem.Raw, count)
	for index := range source {
		source[index] = problem.Raw{ID: uint64(index), Timestamp: int64(index) * 1000, Value: float64(index%100) * 0.5, Kind: uint32(index % 4)}
	}
	return source
}

func convert[T any](source []problem.Raw, build func(problem.Raw) T) []T {
	result := make([]T, len(source))
	for index, raw := range source {
		result[index] = build(raw)
	}
	return result
}

func TestSolutionsMatchProblem(t *testing.T) {
	source := rawEvents(1000)
	want := problem.SumKind(problem.LoadEvents(source), 2)
	valuesSource := convert(source, func(raw problem.Raw) solution_values.Raw { return solution_values.Raw(raw) })
	arenaSource := convert(source, func(raw problem.Raw) solution_arena.Raw { return solution_arena.Raw(raw) })
	stackSource := convert(source, func(raw problem.Raw) solution_stackvar.Raw { return solution_stackvar.Raw(raw) })
	if got := solution_values.SumKind(solution_values.LoadEvents(valuesSource), 2); got != want {
		t.Fatalf("values: got %v want %v", got, want)
	}
	if got := solution_arena.SumKind(solution_arena.LoadEvents(arenaSource), 2); got != want {
		t.Fatalf("arena: got %v want %v", got, want)
	}
	if got := solution_stackvar.SumKind(solution_stackvar.LoadEvents(stackSource), 2); got != want {
		t.Fatalf("stackvar: got %v want %v", got, want)
	}
}

const eventCount = 500_000

func BenchmarkLoad(b *testing.B) {
	source := rawEvents(eventCount)
	valuesSource := convert(source, func(raw problem.Raw) solution_values.Raw { return solution_values.Raw(raw) })
	arenaSource := convert(source, func(raw problem.Raw) solution_arena.Raw { return solution_arena.Raw(raw) })
	stackSource := convert(source, func(raw problem.Raw) solution_stackvar.Raw { return solution_stackvar.Raw(raw) })
	b.Run("problem", func(b *testing.B) {
		for b.Loop() {
			problem.LoadEvents(source)
		}
	})
	b.Run("solution_values", func(b *testing.B) {
		for b.Loop() {
			solution_values.LoadEvents(valuesSource)
		}
	})
	b.Run("solution_arena", func(b *testing.B) {
		for b.Loop() {
			solution_arena.LoadEvents(arenaSource)
		}
	})
	b.Run("solution_stackvar", func(b *testing.B) {
		for b.Loop() {
			solution_stackvar.LoadEvents(stackSource)
		}
	})
}

func BenchmarkSum(b *testing.B) {
	source := rawEvents(eventCount)
	problemEvents := problem.LoadEvents(source)
	valuesEvents := solution_values.LoadEvents(convert(source, func(raw problem.Raw) solution_values.Raw { return solution_values.Raw(raw) }))
	arenaEvents := solution_arena.LoadEvents(convert(source, func(raw problem.Raw) solution_arena.Raw { return solution_arena.Raw(raw) }))
	stackEvents := solution_stackvar.LoadEvents(convert(source, func(raw problem.Raw) solution_stackvar.Raw { return solution_stackvar.Raw(raw) }))
	b.Run("problem", func(b *testing.B) {
		for b.Loop() {
			problem.SumKind(problemEvents, 2)
		}
	})
	b.Run("solution_values", func(b *testing.B) {
		for b.Loop() {
			solution_values.SumKind(valuesEvents, 2)
		}
	})
	b.Run("solution_arena", func(b *testing.B) {
		for b.Loop() {
			solution_arena.SumKind(arenaEvents, 2)
		}
	})
	b.Run("solution_stackvar", func(b *testing.B) {
		for b.Loop() {
			solution_stackvar.SumKind(stackEvents, 2)
		}
	})
}

// One full garbage collection while the events stay alive: shows what the collector has to scan.
func BenchmarkGCWithLiveEvents(b *testing.B) {
	source := rawEvents(eventCount)
	b.Run("problem", func(b *testing.B) {
		events := problem.LoadEvents(source)
		for b.Loop() {
			runtime.GC()
		}
		runtime.KeepAlive(events)
	})
	b.Run("solution_values", func(b *testing.B) {
		events := solution_values.LoadEvents(convert(source, func(raw problem.Raw) solution_values.Raw { return solution_values.Raw(raw) }))
		for b.Loop() {
			runtime.GC()
		}
		runtime.KeepAlive(events)
	})
	b.Run("solution_arena", func(b *testing.B) {
		events := solution_arena.LoadEvents(convert(source, func(raw problem.Raw) solution_arena.Raw { return solution_arena.Raw(raw) }))
		for b.Loop() {
			runtime.GC()
		}
		runtime.KeepAlive(events)
	})
	b.Run("solution_stackvar", func(b *testing.B) {
		events := solution_stackvar.LoadEvents(convert(source, func(raw problem.Raw) solution_stackvar.Raw { return solution_stackvar.Raw(raw) }))
		for b.Loop() {
			runtime.GC()
		}
		runtime.KeepAlive(events)
	})
}
