package contextusage_test

import (
	"context"
	"encoding/json"
	"errors"
	"go/ast"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"nerzal.github.io/interview/api-design/002-context-usage/problem"
	"nerzal.github.io/interview/api-design/002-context-usage/solution_ctxfirst"
	"nerzal.github.io/interview/api-design/002-context-usage/solution_keepstruct"
	"nerzal.github.io/interview/api-design/002-context-usage/solution_methods"
)

// Consumer code written against problem/store.go. It must keep compiling against a valid solution.
const oldConsumer = `package consumer
import (
	"context"
	"time"
	store "example.com/store"
)
func Use(ctx context.Context) error {
	s := store.NewStore(ctx, time.Second)
	if _, err := s.Get("k", ctx); err != nil {
		return err
	}
	return s.Refresh("k")
}`

var (
	fileSet = token.NewFileSet()
	stdlib  = importer.ForCompiler(fileSet, "source", nil)
)

type libraryImporter struct{ library *types.Package }

func (i libraryImporter) Import(path string) (*types.Package, error) {
	if path == "example.com/store" {
		return i.library, nil
	}
	return stdlib.Import(path)
}

func compileErrors(t *testing.T, directory, source string) []error {
	t.Helper()
	entries, err := os.ReadDir(directory)
	if err != nil {
		t.Fatal(err)
	}
	var files []*ast.File
	for _, entry := range entries {
		if strings.HasSuffix(entry.Name(), ".go") {
			file, err := parser.ParseFile(fileSet, filepath.Join(directory, entry.Name()), nil, 0)
			if err != nil {
				t.Fatal(err)
			}
			files = append(files, file)
		}
	}
	library, err := (&types.Config{Importer: stdlib}).Check("example.com/store", fileSet, files, nil)
	if err != nil {
		t.Fatalf("%s does not compile on its own: %v", directory, err)
	}
	consumer, err := parser.ParseFile(fileSet, "consumer.go", source, 0)
	if err != nil {
		t.Fatal(err)
	}
	var problems []error
	config := types.Config{Importer: libraryImporter{library}, Error: func(err error) { problems = append(problems, err) }}
	_, _ = config.Check("consumer", fileSet, []*ast.File{consumer}, nil)
	return problems
}

func solutionFlags(t *testing.T) map[string]bool {
	t.Helper()
	raw, err := os.ReadFile("exercise.json")
	if err != nil {
		t.Fatal(err)
	}
	var content struct {
		Steps []struct {
			Type    string `json:"type"`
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
	for _, current := range content.Steps {
		for _, item := range current.Choices {
			flags[filepath.Dir(item.File)] = item.Valid
		}
	}
	return flags
}

// cancelledGet returns how long a Get with an already cancelled per-call context took and its error.
func cancelledGet(latency time.Duration, get func(ctx context.Context) error) (time.Duration, error) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	start := time.Now()
	err := get(ctx)
	return time.Since(start), err
}

const latency = 300 * time.Millisecond

func stopsOnCancel(get func(ctx context.Context) error) bool {
	elapsed, err := cancelledGet(latency, get)
	return errors.Is(err, context.Canceled) && elapsed < latency/2
}

func TestProblemIgnoresPerCallCancellation(t *testing.T) {
	store := problem.NewStore(context.Background(), latency)
	if stopsOnCancel(func(ctx context.Context) error { _, err := store.Get("k", ctx); return err }) {
		t.Fatal("problem.Get unexpectedly honours the per-call context")
	}
}

// valid = does not break old consumers AND really stops work when the caller cancels.
func TestValidFlagsMatchCompilerAndCancellation(t *testing.T) {
	behaviour := map[string]bool{
		"solution_methods": stopsOnCancel(func(ctx context.Context) error {
			_, err := solution_methods.New(latency).GetContext(ctx, "k")
			return err
		}),
		"solution_ctxfirst": stopsOnCancel(func(ctx context.Context) error {
			_, err := solution_ctxfirst.NewStore(latency).Get(ctx, "k")
			return err
		}),
		"solution_keepstruct": stopsOnCancel(func(ctx context.Context) error {
			_, err := solution_keepstruct.NewStore(context.Background(), latency).Get("k", ctx)
			return err
		}),
	}
	if errs := compileErrors(t, "problem", oldConsumer); len(errs) != 0 {
		t.Fatalf("baseline consumer must compile against problem/: %v", errs)
	}
	for directory, valid := range solutionFlags(t) {
		compiles := len(compileErrors(t, directory, oldConsumer)) == 0
		if got := compiles && behaviour[directory]; got != valid {
			t.Errorf("%s: valid=%v but compiles=%v and stopsOnCancel=%v", directory, valid, compiles, behaviour[directory])
		}
	}
}

func TestDeprecatedMethodsKeepWorking(t *testing.T) {
	lifetime, cancel := context.WithCancel(context.Background())
	store := solution_methods.NewStore(lifetime, time.Millisecond)
	if value, err := store.Get("k", context.Background()); err != nil || value != "value:k" {
		t.Fatalf("Get = %q, %v", value, err)
	}
	if err := store.Refresh("k"); err != nil {
		t.Fatal(err)
	}
	cancel()
	if _, err := store.Get("k", context.Background()); !errors.Is(err, context.Canceled) {
		t.Fatalf("legacy lifetime context must still stop Get, got %v", err)
	}
}

func TestDeadlineIsReportedAsDeadlineExceeded(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()
	if err := solution_methods.New(5*time.Second).RefreshContext(ctx, "k"); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("err = %v", err)
	}
}
