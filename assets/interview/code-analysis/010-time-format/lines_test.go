package timeformat_test

import (
	"testing"
	"time"

	"nerzal.github.io/interview/code-analysis/010-time-format/problem"
	"nerzal.github.io/interview/code-analysis/010-time-format/solution_append"
	"nerzal.github.io/interview/code-analysis/010-time-format/solution_cache"
	"nerzal.github.io/interview/code-analysis/010-time-format/solution_perrow"
)

func testSamples(count int) []problem.Sample {
	start := time.Date(2026, 12, 14, 6, 30, 0, 123456789, time.FixedZone("CET", 3600))
	samples := make([]problem.Sample, count)
	for index := range samples {
		samples[index] = problem.Sample{At: start.Add(time.Duration(index) * 1500 * time.Microsecond), Value: float64(index) * 0.37}
	}
	return samples
}

func convert[T any](samples []problem.Sample, build func(time.Time, float64) T) []T {
	result := make([]T, len(samples))
	for index, sample := range samples {
		result[index] = build(sample.At, sample.Value)
	}
	return result
}

func appendSamples(samples []problem.Sample) []solution_append.Sample {
	return convert(samples, func(at time.Time, value float64) solution_append.Sample {
		return solution_append.Sample{At: at, Value: value}
	})
}

func perRowSamples(samples []problem.Sample) []solution_perrow.Sample {
	return convert(samples, func(at time.Time, value float64) solution_perrow.Sample {
		return solution_perrow.Sample{At: at, Value: value}
	})
}

func cacheSamples(samples []problem.Sample) []solution_cache.Sample {
	return convert(samples, func(at time.Time, value float64) solution_cache.Sample {
		return solution_cache.Sample{At: at, Value: value}
	})
}

func collect(encode func(sink func([]byte))) []string {
	var lines []string
	encode(func(line []byte) { lines = append(lines, string(line)) })
	return lines
}

func TestSolutionsMatchProblem(t *testing.T) {
	samples := testSamples(300)
	want := collect(func(sink func([]byte)) { problem.EncodeSamples(samples, sink) })
	results := map[string][]string{
		"append": collect(func(sink func([]byte)) { solution_append.EncodeSamples(appendSamples(samples), sink) }),
		"perrow": collect(func(sink func([]byte)) { solution_perrow.EncodeSamples(perRowSamples(samples), sink) }),
		"cache":  collect(func(sink func([]byte)) { solution_cache.EncodeSamples(cacheSamples(samples), sink) }),
	}
	for name, got := range results {
		if len(got) != len(want) {
			t.Fatalf("%s: %d lines, want %d", name, len(got), len(want))
		}
		for index := range want {
			if got[index] != want[index] {
				t.Fatalf("%s line %d: got %q want %q", name, index, got[index], want[index])
			}
		}
	}
}

func BenchmarkEncode(b *testing.B) {
	samples := testSamples(10000)
	appendInput, perRowInput, cacheInput := appendSamples(samples), perRowSamples(samples), cacheSamples(samples)
	total := 0
	sink := func(line []byte) { total += len(line) }
	b.Run("problem", func(b *testing.B) {
		for b.Loop() {
			problem.EncodeSamples(samples, sink)
		}
	})
	b.Run("solution_append", func(b *testing.B) {
		for b.Loop() {
			solution_append.EncodeSamples(appendInput, sink)
		}
	})
	b.Run("solution_perrow", func(b *testing.B) {
		for b.Loop() {
			solution_perrow.EncodeSamples(perRowInput, sink)
		}
	})
	b.Run("solution_cache", func(b *testing.B) {
		// A real stream never repeats a timestamp, so every iteration shifts all of them to unseen values.
		for b.Loop() {
			for index := range cacheInput {
				cacheInput[index].At = cacheInput[index].At.Add(24 * time.Hour)
			}
			solution_cache.EncodeSamples(cacheInput, sink)
		}
	})
	_ = total
}
