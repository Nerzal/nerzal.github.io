package benchmemreading_test

import (
	"testing"

	"nerzal.github.io/interview/profiling/013-benchmem-reading/problem"
)

func numbers() []int {
	list := make([]int, 100)
	for index := range list {
		list[index] = index * 7
	}
	return list
}

func TestJoinVariantsAgree(t *testing.T) {
	list := numbers()
	want := problem.JoinConcat(list)
	if problem.JoinBuilder(list) != want || problem.JoinPrealloc(list) != want {
		t.Fatal("all three joins must produce the same string")
	}
}

func BenchmarkJoinConcat(b *testing.B) {
	list := numbers()
	b.ReportAllocs()
	for b.Loop() {
		problem.JoinConcat(list)
	}
}

func BenchmarkJoinBuilder(b *testing.B) {
	list := numbers()
	b.ReportAllocs()
	for b.Loop() {
		problem.JoinBuilder(list)
	}
}

func BenchmarkJoinPrealloc(b *testing.B) {
	list := numbers()
	b.ReportAllocs()
	for b.Loop() {
		problem.JoinPrealloc(list)
	}
}
