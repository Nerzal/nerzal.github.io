package firstcpuprofile_test

import (
	"fmt"
	"testing"

	"nerzal.github.io/interview/profiling/011-first-cpu-profile/problem"
)

func words() []string {
	list := make([]string, 1000)
	for index := range list {
		list[index] = fmt.Sprintf("Word-%d", index)
	}
	return list
}

func TestScoreIsStable(t *testing.T) {
	list := words()
	if problem.Score(list) != problem.Score(list) {
		t.Fatal("Score must be deterministic")
	}
}

func BenchmarkScore(b *testing.B) {
	list := words()
	for b.Loop() {
		problem.Score(list)
	}
}
