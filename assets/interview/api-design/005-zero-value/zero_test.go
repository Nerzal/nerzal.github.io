package zerovalue_test

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"nerzal.github.io/interview/api-design/005-zero-value/solution_constructor"
	"nerzal.github.io/interview/api-design/005-zero-value/solution_lazy"
	"nerzal.github.io/interview/api-design/005-zero-value/solution_pointer"
)

func panics(run func()) (panicked bool) {
	defer func() { panicked = recover() != nil }()
	run()
	return false
}

// problem/ is behind a build tag because go vet rejects it. Prove that, and that its tests pass.
func TestProblemFailsCopylocksAndPanicsOnZeroValue(t *testing.T) {
	output, err := exec.Command("go", "vet", "-tags", "exercise", "./problem").CombinedOutput()
	if err == nil || !strings.Contains(string(output), "Total passes lock by value") {
		t.Fatalf("go vet should report copylocks, got err=%v output=%s", err, output)
	}
	if output, err := exec.Command("go", "test", "-vet=off", "-tags", "exercise", "./problem").CombinedOutput(); err != nil {
		t.Fatalf("problem tests failed: %v\n%s", err, output)
	}
}

func TestValidFlagsMatchZeroValue(t *testing.T) {
	raw, err := os.ReadFile("exercise.json")
	if err != nil {
		t.Fatal(err)
	}
	var content struct {
		Steps []struct {
			Choices []struct {
				Valid bool   `json:"valid"`
				File  string `json:"file"`
			} `json:"choices"`
		} `json:"steps"`
	}
	if err := json.Unmarshal(raw, &content); err != nil {
		t.Fatal(err)
	}
	zeroValueWorks := map[string]bool{
		"solution_lazy":        !panics(func() { var counter solution_lazy.Counter; counter.Inc("a") }),
		"solution_constructor": !panics(func() { var counter solution_constructor.Counter; counter.Inc("a") }),
		"solution_pointer":     !panics(func() { var counter solution_pointer.Counter; counter.Inc("a") }),
	}
	for _, current := range content.Steps {
		for _, item := range current.Choices {
			directory := filepath.Dir(item.File)
			if zeroValueWorks[directory] != item.Valid {
				t.Errorf("%s: valid=%v but zero value works=%v", directory, item.Valid, zeroValueWorks[directory])
			}
		}
	}
}

func TestLazyCounterIsSafeConcurrentlyAndNilSafe(t *testing.T) {
	var counter solution_lazy.Counter
	var group sync.WaitGroup
	for range 50 {
		group.Go(func() {
			for range 100 {
				counter.Inc("a")
			}
		})
	}
	group.Wait()
	if counter.Total() != 5000 {
		t.Fatalf("total = %d", counter.Total())
	}
	var disabled *solution_lazy.Counter
	disabled.Inc("a")
	if disabled.Total() != 0 || panics(func() { solution_lazy.Handle(solution_lazy.Options{}) }) {
		t.Fatal("nil counter must be a no-op")
	}
}

// A mutex behind a pointer makes copies compile cleanly, but the copy silently shares state.
func TestPointerMutexCopyAliasesState(t *testing.T) {
	original := solution_pointer.NewCounter()
	duplicate := original
	duplicate.Inc("a")
	if original.Total() != 1 {
		t.Fatal("expected the copy to share counts with the original")
	}
}
