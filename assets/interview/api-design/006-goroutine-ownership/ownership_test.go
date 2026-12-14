package goroutineownership_test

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
	"runtime"
	"strings"
	"sync"
	"testing"
	"testing/synctest"
	"time"

	"nerzal.github.io/interview/api-design/006-goroutine-ownership/problem"
	"nerzal.github.io/interview/api-design/006-goroutine-ownership/solution_close"
	"nerzal.github.io/interview/api-design/006-goroutine-ownership/solution_ctx"
	"nerzal.github.io/interview/api-design/006-goroutine-ownership/solution_sync"
)

// Consumer code written against problem/writer.go.
const oldConsumer = `package consumer
import writer "example.com/writer"
func Use(sink func([]string)) error {
	w := writer.NewWriter(sink)
	var write func(string) error = w.Write
	return write("a")
}`

var (
	fileSet = token.NewFileSet()
	stdlib  = importer.ForCompiler(fileSet, "source", nil)
)

type libraryImporter struct{ library *types.Package }

func (i libraryImporter) Import(path string) (*types.Package, error) {
	if path == "example.com/writer" {
		return i.library, nil
	}
	return stdlib.Import(path)
}

func compiles(t *testing.T, directory, source string) bool {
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
	library, err := (&types.Config{Importer: stdlib}).Check("example.com/writer", fileSet, files, nil)
	if err != nil {
		t.Fatalf("%s does not compile on its own: %v", directory, err)
	}
	consumer, err := parser.ParseFile(fileSet, "consumer.go", source, 0)
	if err != nil {
		t.Fatal(err)
	}
	failed := false
	config := types.Config{Importer: libraryImporter{library}, Error: func(error) { failed = true }}
	_, _ = config.Check("consumer", fileSet, []*ast.File{consumer}, nil)
	return !failed
}

// rowsRecorder is a sink that is safe to read from the test goroutine.
type rowsRecorder struct {
	mutex sync.Mutex
	rows  []string
}

func (r *rowsRecorder) sink(batch []string) {
	r.mutex.Lock()
	defer r.mutex.Unlock()
	r.rows = append(r.rows, batch...)
}

func (r *rowsRecorder) count() int {
	r.mutex.Lock()
	defer r.mutex.Unlock()
	return len(r.rows)
}

func TestValidFlagsMatchCompilerAndBehaviour(t *testing.T) {
	starters := map[string]func(sink func([]string)) (func(string) error, func()){
		"solution_close": func(sink func([]string)) (func(string) error, func()) {
			w := solution_close.NewWriter(sink)
			return w.Write, func() { _ = w.Close() }
		},
		"solution_ctx": func(sink func([]string)) (func(string) error, func()) {
			ctx, cancel := context.WithCancel(context.Background())
			w := solution_ctx.NewWriter(ctx, sink)
			return w.Write, cancel
		},
		"solution_sync": func(sink func([]string)) (func(string) error, func()) {
			w := solution_sync.NewWriter(sink)
			return w.Write, func() {}
		},
	}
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
	if !compiles(t, "problem", oldConsumer) {
		t.Fatal("baseline: old consumer must compile against problem/")
	}
	for _, current := range content.Steps {
		for _, item := range current.Choices {
			directory := filepath.Dir(item.File)
			delivered := false
			synctest.Test(t, func(t *testing.T) {
				recorder := &rowsRecorder{}
				write, stop := starters[directory](recorder.sink)
				if err := write("a"); err != nil {
					t.Error(err)
				}
				time.Sleep(50 * time.Millisecond)
				synctest.Wait()
				delivered = recorder.count() == 1
				stop()
			})
			if got := compiles(t, directory, oldConsumer) && delivered; got != item.Valid {
				t.Errorf("%s: valid=%v but compiles+delivers=%v (delivers=%v)", directory, item.Valid, got, delivered)
			}
		}
	}
}

func TestProblemLeaksOneGoroutinePerWriter(t *testing.T) {
	before := runtime.NumGoroutine()
	for range 5 {
		_ = problem.NewWriter(func([]string) {})
	}
	time.Sleep(20 * time.Millisecond)
	if leaked := runtime.NumGoroutine() - before; leaked < 5 {
		t.Fatalf("expected 5 leaked goroutines, got %d", leaked)
	}
}

// synctest.Test panics if a goroutine is still blocked when the test function returns: it is the leak detector.
func TestCloseFlushesIsIdempotentAndLeavesNoGoroutine(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		recorder := &rowsRecorder{}
		writer := solution_close.NewWriter(recorder.sink)
		_ = writer.Write("a")
		_ = writer.Write("b")
		if err := writer.Close(); err != nil {
			t.Fatal(err)
		}
		if err := writer.Close(); err != nil {
			t.Fatal("second Close must be a no-op")
		}
		if recorder.count() != 2 {
			t.Fatalf("Close must flush pending rows, sink has %d", recorder.count())
		}
		if err := writer.Write("c"); !errors.Is(err, solution_close.ErrClosed) {
			t.Fatalf("Write after Close = %v", err)
		}
	})
}

func TestContextVariantStopsOnCancel(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		recorder := &rowsRecorder{}
		writer := solution_ctx.NewWriter(ctx, recorder.sink)
		_ = writer.Write("a")
		cancel()
		synctest.Wait()
		if recorder.count() != 1 {
			t.Fatalf("cancel must flush, sink has %d", recorder.count())
		}
	})
}

func TestSyncVariantNeedsExplicitFlush(t *testing.T) {
	recorder := &rowsRecorder{}
	writer := solution_sync.NewWriter(recorder.sink)
	_ = writer.Write("a")
	time.Sleep(30 * time.Millisecond)
	if recorder.count() != 0 {
		t.Fatal("no timer should flush")
	}
	writer.Flush()
	if recorder.count() != 1 {
		t.Fatal("Flush must deliver")
	}
}
