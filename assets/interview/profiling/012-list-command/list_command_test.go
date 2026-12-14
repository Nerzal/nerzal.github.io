package listcommand_test

import (
	"fmt"
	"testing"

	"nerzal.github.io/interview/profiling/012-list-command/problem"
)

func logLines() []string {
	lines := make([]string, 2000)
	for index := range lines {
		lines[index] = fmt.Sprintf("2026-12-14T10:00:%02d INFO user=Customer%d action=login from=10.0.%d.%d", index%60, index, index%250, index%100)
	}
	return lines
}

func TestCountMentions(t *testing.T) {
	lines := []string{"user=Alice login", "user=bob login", "ALICE logout"}
	if got := problem.CountMentions(lines, "alice"); got != 2 {
		t.Fatalf("got %d mentions, want 2", got)
	}
}

func BenchmarkCountMentions(b *testing.B) {
	lines := logLines()
	for b.Loop() {
		problem.CountMentions(lines, "customer1999")
	}
}
