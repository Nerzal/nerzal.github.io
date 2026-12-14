package diffbase_test

import (
	"fmt"
	"strings"
	"testing"

	"nerzal.github.io/interview/profiling/017-diff-base/problem"
)

func names(count int) []string {
	list := make([]string, count)
	for index := range list {
		list[index] = fmt.Sprintf("user-%d", index)
	}
	return list
}

func TestReport(t *testing.T) {
	got := problem.Report([]string{"ada", "bob"})
	if got != "0: ada\n1: bob\n" {
		t.Fatalf("unexpected report %q", got)
	}
}

// TestWorkload exists to be profiled: see doc.go.
func TestWorkload(t *testing.T) {
	list := names(2000)
	if got := problem.Report(list); !strings.HasSuffix(got, "1999: user-1999\n") {
		t.Fatal("report must end with the last record")
	}
}
