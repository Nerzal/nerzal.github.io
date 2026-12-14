package injectableclock_test

import (
	"encoding/json"
	"errors"
	"go/ast"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	problem "nerzal.github.io/interview/api-design/020-injectable-clock/problem"
	clock "nerzal.github.io/interview/api-design/020-injectable-clock/solution_clock"
	global "nerzal.github.io/interview/api-design/020-injectable-clock/solution_global"
	fake "nerzal.github.io/interview/api-design/020-injectable-clock/solution_synctest"
)

const oldConsumer = `package consumer
import db "example.com/db"
func Use() error { return db.New().Do(func() error { return nil }) }`

// A constructor with options is variadic, so its type is no longer func() *Client.
const functionValueConsumer = `package consumer
import db "example.com/db"
var newClient func() *db.Client = db.New`

var (
	fileSet = token.NewFileSet()
	stdlib  = importer.ForCompiler(fileSet, "source", nil)
)

type libraryImporter struct {
	path    string
	library *types.Package
}

func (i libraryImporter) Import(path string) (*types.Package, error) {
	if path == i.path {
		return i.library, nil
	}
	return stdlib.Import(path)
}

func parseDirectory(t *testing.T, directory string) []*ast.File {
	t.Helper()
	paths, err := filepath.Glob(filepath.Join(directory, "*.go"))
	if err != nil || len(paths) == 0 {
		t.Fatalf("no Go files in %s: %v", directory, err)
	}
	var files []*ast.File
	for _, path := range paths {
		if strings.HasSuffix(path, "_test.go") {
			continue
		}
		file, err := parser.ParseFile(fileSet, path, nil, parser.ParseComments)
		if err != nil {
			t.Fatal(err)
		}
		files = append(files, file)
	}
	return files
}

// compiles type-checks the library in directory, then the consumer source against it.
func compiles(t *testing.T, directory, libraryPath, source string) bool {
	t.Helper()
	library, err := (&types.Config{Importer: stdlib}).Check(libraryPath, fileSet, parseDirectory(t, directory), nil)
	if err != nil {
		t.Fatalf("%s does not compile on its own: %v", directory, err)
	}
	consumer, err := parser.ParseFile(fileSet, "consumer.go", source, 0)
	if err != nil {
		t.Fatal(err)
	}
	failed := false
	config := types.Config{Importer: libraryImporter{libraryPath, library}, Error: func(error) { failed = true }}
	_, _ = config.Check("consumer", fileSet, []*ast.File{consumer}, nil)
	return !failed
}

// validFlags maps each choice directory in exercise.json to its valid flag.
func validFlags(t *testing.T) map[string]bool {
	t.Helper()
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
	flags := map[string]bool{}
	for _, step := range content.Steps {
		for _, item := range step.Choices {
			flags[filepath.Dir(item.File)] = item.Valid
		}
	}
	return flags
}

var boom = errors.New("boom")

func exportedVariables(t *testing.T, directory string) []string {
	t.Helper()
	library, err := (&types.Config{Importer: stdlib}).Check("example.com/db", fileSet, parseDirectory(t, directory), nil)
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, name := range library.Scope().Names() {
		if variable, ok := library.Scope().Lookup(name).(*types.Var); ok && variable.Exported() {
			names = append(names, name)
		}
	}
	return names
}

// realSeconds measures how long work really takes, bubble or not.
// instantLimit separates "returned without sleeping" from the 700ms of real backoff, with room for slow CI runners.
const instantLimit = 500 * time.Millisecond

func realSeconds(work func()) time.Duration {
	start := time.Now()
	work()
	return time.Since(start)
}

func TestProblemSleepsForRealUnlessTimeIsFaked(t *testing.T) {
	var fakeElapsed time.Duration
	real := realSeconds(func() {
		synctest.Test(t, func(t *testing.T) {
			start := time.Now()
			_ = problem.New().Do(func() error { return boom })
			fakeElapsed = time.Since(start)
		})
	})
	if fakeElapsed < 700*time.Millisecond || real > instantLimit {
		t.Fatalf("the code sleeps at least 700ms (fake %v), only the bubble made it instant (real %v)", fakeElapsed, real)
	}
}

func TestInjectedSleepGivesExactDelaysAndNoWaiting(t *testing.T) {
	var delays []time.Duration
	client := clock.New(
		clock.WithSleep(func(delay time.Duration) { delays = append(delays, delay) }),
		clock.WithJitter(func(time.Duration) time.Duration { return 0 }),
	)
	real := realSeconds(func() { _ = client.Do(func() error { return boom }) })
	want := []time.Duration{100 * time.Millisecond, 200 * time.Millisecond, 400 * time.Millisecond}
	if !slices.Equal(delays, want) || real > instantLimit {
		t.Fatalf("delays %v in %v, want %v without waiting", delays, real, want)
	}
}

// Without a seed hook the schedule is random, so a synctest assertion can only be a range.
func TestSynctestGivesOnlyARange(t *testing.T) {
	real := realSeconds(func() {
		synctest.Test(t, func(t *testing.T) {
			start := time.Now()
			_ = fake.New().Do(func() error { return boom })
			if elapsed := time.Since(start); elapsed < 700*time.Millisecond || elapsed >= 1400*time.Millisecond {
				t.Errorf("elapsed %v outside [700ms, 1400ms)", elapsed)
			}
		})
	})
	if real > instantLimit {
		t.Fatalf("a bubble must not wait for real, took %v", real)
	}
}

// A shared hook sees the retries of every client in the process, not only the one under test.
func TestGlobalHookCapturesUnrelatedClients(t *testing.T) {
	original := global.Sleep
	t.Cleanup(func() { global.Sleep = original })
	var delays []time.Duration
	global.Sleep = func(delay time.Duration) { delays = append(delays, delay) }
	_ = global.New().Do(func() error { return boom }) // the test's own client
	_ = global.New().Do(func() error { return boom }) // code somewhere else in the same binary
	if len(delays) != 6 {
		t.Fatalf("expected 3 delays from each client, got %d", len(delays))
	}
}

func TestVariadicConstructorBreaksFunctionValues(t *testing.T) {
	if !compiles(t, "solution_clock", "example.com/db", oldConsumer) || compiles(t, "solution_clock", "example.com/db", functionValueConsumer) {
		t.Fatal("calls keep compiling, but func() *Client no longer accepts New")
	}
	if !compiles(t, "problem", "example.com/db", functionValueConsumer) {
		t.Fatal("the problem's New is a plain func() *Client")
	}
}

// testRuns time how long a failing Do takes when the test uses each solution's own testing technique.
var testRuns = map[string]func(t *testing.T) time.Duration{
	"solution_clock": func(t *testing.T) time.Duration {
		client := clock.New(clock.WithSleep(func(time.Duration) {}), clock.WithJitter(func(time.Duration) time.Duration { return 0 }))
		return realSeconds(func() { _ = client.Do(func() error { return boom }) })
	},
	"solution_synctest": func(t *testing.T) time.Duration {
		return realSeconds(func() {
			synctest.Test(t, func(t *testing.T) { _ = fake.New().Do(func() error { return boom }) })
		})
	},
	"solution_global": func(t *testing.T) time.Duration {
		original := global.Sleep
		defer func() { global.Sleep = original }()
		global.Sleep = func(time.Duration) {}
		return realSeconds(func() { _ = global.New().Do(func() error { return boom }) })
	},
}

// Valid means: tests run fast, nothing is shared between clients, and old callers compile.
func TestValidFlagsMatchTestability(t *testing.T) {
	for directory, valid := range validFlags(t) {
		fast := testRuns[directory](t) < instantLimit
		good := fast && len(exportedVariables(t, directory)) == 0 && compiles(t, directory, "example.com/db", oldConsumer)
		if good != valid {
			t.Errorf("%s: valid=%v but fast=%v shared=%v", directory, valid, fast, exportedVariables(t, directory))
		}
	}
}
