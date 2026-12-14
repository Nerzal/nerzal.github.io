package inliningreport_test

import (
	"testing"

	"nerzal.github.io/interview/profiling/018-inlining-report/problem/after"
	"nerzal.github.io/interview/profiling/018-inlining-report/problem/before"
	"nerzal.github.io/interview/profiling/018-inlining-report/problem/fixed"
)

func values() []int {
	list := make([]int, 4096)
	for index := range list {
		list[index] = (index*37)%200 - 50
	}
	return list
}

func TestVersionsAgree(t *testing.T) {
	list := values()
	want := before.Apply(list)
	if after.Apply(list) != want || fixed.Apply(list) != want {
		t.Fatal("all versions must clamp the same way")
	}
}

func TestEmptyRangePanics(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Fatal("expected a panic for an empty range")
		}
	}()
	fixed.Clamp(1, 10, 5)
}

func BenchmarkBefore(b *testing.B) {
	list := values()
	for b.Loop() {
		before.Apply(list)
	}
}

func BenchmarkAfter(b *testing.B) {
	list := values()
	for b.Loop() {
		after.Apply(list)
	}
}

func BenchmarkFixed(b *testing.B) {
	list := values()
	for b.Loop() {
		fixed.Apply(list)
	}
}
