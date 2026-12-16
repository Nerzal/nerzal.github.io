package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"testing"
)

var packageClause = regexp.MustCompile(`(?m)^package \w+`)

// TestRunnerJudgesEveryExercise builds the CLI variant of the runner (same interpreter, symbols and
// generic sources as the browser build) and checks it against every algorithm exercise: the reference
// solution must pass and the empty practice stub must fail. A runner gap (missing package, unsupported
// generic) shows up here instead of in a learner's browser.
func TestRunnerJudgesEveryExercise(t *testing.T) {
	if testing.Short() {
		t.Skip("builds the interpreter")
	}
	binary := buildRunner(t)
	exercises, err := filepath.Glob(filepath.Join("..", "..", "algorithms", "*", "practice", "practice_test.go"))
	if err != nil || len(exercises) == 0 {
		t.Fatalf("no practice tests found: %v", err)
	}
	for _, testFile := range exercises {
		practiceDir, err := filepath.Abs(filepath.Dir(testFile))
		if err != nil {
			t.Fatal(err)
		}
		exerciseDir := filepath.Dir(practiceDir)
		t.Run(filepath.Base(exerciseDir), func(t *testing.T) {
			solution := solutionAsPractice(t, exerciseDir)
			if result, output := runCLI(t, binary, practiceDir, solution); result != "PASS" {
				t.Errorf("reference solution: %s\n%s", result, tail(output))
			}
			if result, output := runCLI(t, binary, practiceDir, filepath.Join(practiceDir, "practice.go")); result != "FAIL" {
				t.Errorf("empty practice stub: want FAIL, got %s\n%s", result, tail(output))
			}
		})
	}
}

// TestRunnerReportsPanics: a panic in learner code ends the Go program. The browser worker restarts the
// instance; here the CLI must report it as a failure with the panic text, not as PASS.
func TestRunnerReportsPanics(t *testing.T) {
	if testing.Short() {
		t.Skip("builds the interpreter")
	}
	binary := buildRunner(t)
	practiceDir, err := filepath.Abs(filepath.Join("..", "..", "algorithms", "001-pair-with-sum", "practice"))
	if err != nil {
		t.Fatal(err)
	}
	code := filepath.Join(t.TempDir(), "practice.go")
	source := "package practice\n\nfunc PairWithSum(amounts []int, target int) (int, int, bool) {\n\tvar seen map[int]int\n\tseen[1] = 1\n\treturn 0, 0, false\n}\n"
	if err := os.WriteFile(code, []byte(source), 0o600); err != nil {
		t.Fatal(err)
	}
	result, output := runCLI(t, binary, practiceDir, code)
	if result == "PASS" || !strings.Contains(output, "assignment to entry in nil map") {
		t.Errorf("want a failure with the panic text, got %s\n%s", result, tail(output))
	}
}

// buildRunner builds the CLI variant: same interpreter, symbols and generic sources as the browser build.
func buildRunner(t *testing.T) string {
	t.Helper()
	binary := filepath.Join(t.TempDir(), "gorunner")
	if runtime.GOOS == "windows" {
		binary += ".exe"
	}
	if output, err := exec.Command("go", "build", "-o", binary, ".").CombinedOutput(); err != nil {
		t.Fatalf("build runner: %v\n%s", err, output)
	}
	return binary
}

// solutionAsPractice copies solution.go into a temp file with the practice package clause.
func solutionAsPractice(t *testing.T, exerciseDir string) string {
	t.Helper()
	source, err := os.ReadFile(filepath.Join(exerciseDir, "solution.go"))
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "practice.go")
	if err := os.WriteFile(path, packageClause.ReplaceAll(source, []byte("package practice")), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func runCLI(t *testing.T, binary, practiceDir, code string) (string, string) {
	t.Helper()
	command := exec.Command(binary, code, filepath.Join(practiceDir, "practice_test.go"))
	command.Dir = practiceDir
	output, _ := command.CombinedOutput()
	for line := range strings.Lines(string(output)) {
		if result, found := strings.CutPrefix(line, "RESULT "); found {
			return strings.TrimSpace(result), string(output)
		}
	}
	return "NO RESULT", string(output)
}

func tail(output string) string {
	lines := strings.Split(strings.TrimSpace(output), "\n")
	return strings.Join(lines[max(0, len(lines)-12):], "\n")
}

// TestCompletionsCoverWhatTheSolutionsUse: the editor suggests members the runner really offers, including
// the generic replacements, which are not in the extracted symbols.
func TestCompletionsCoverWhatTheSolutionsUse(t *testing.T) {
	byPackage := completions()
	for path, want := range map[string][]string{
		"strings": {"Split", "Builder"}, "slices": {"Sort", "SortFunc", "Contains"}, "cmp": {"Compare", "Ordered"},
		"container/heap": {"Push", "Interface"}, "container/list": {"New"}, "math": {"MaxInt"},
	} {
		labels := map[string]bool{}
		for _, completion := range byPackage[path] {
			labels[completion.Label] = true
		}
		for _, name := range want {
			if !labels[name] {
				t.Errorf("%s.%s missing from the completions", path, name)
			}
		}
	}
}
