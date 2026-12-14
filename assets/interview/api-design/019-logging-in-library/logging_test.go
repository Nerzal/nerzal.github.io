package logginginlibrary_test

import (
	"context"
	"encoding/json"
	"errors"
	"go/ast"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"log/slog"
	"os"
	"path/filepath"
	"testing"

	problem "nerzal.github.io/interview/api-design/019-logging-in-library/problem"
	defaults "nerzal.github.io/interview/api-design/019-logging-in-library/solution_default"
	returning "nerzal.github.io/interview/api-design/019-logging-in-library/solution_return"
	logging "nerzal.github.io/interview/api-design/019-logging-in-library/solution_slog"
)

// v1 callers construct with New() and call Query.
const oldConsumer = `package consumer
import db "example.com/db"
func Use() error { return db.New().Query("SELECT 1") }`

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

// capture is a slog.Handler that keeps every record, whatever its level.
type capture struct{ records *[]slog.Record }

func (c capture) Enabled(context.Context, slog.Level) bool { return true }
func (c capture) Handle(_ context.Context, record slog.Record) error {
	*c.records = append(*c.records, record)
	return nil
}
func (c capture) WithAttrs([]slog.Attr) slog.Handler { return c }
func (c capture) WithGroup(string) slog.Handler      { return c }

// recordsFromGlobalLoggers runs work while the process-wide slog and log loggers feed a capture handler.
// log.Printf calls arrive as Info records. The test is sequential on purpose: it changes global state.
func recordsFromGlobalLoggers(work func()) []slog.Record {
	var records []slog.Record
	previous := slog.Default()
	slog.SetDefault(slog.New(capture{&records}))
	defer slog.SetDefault(previous)
	work()
	return records
}

func TestProblemWritesToTheProcessWideLogger(t *testing.T) {
	records := recordsFromGlobalLoggers(func() { _ = problem.New().Query("") })
	if len(records) != 2 {
		t.Fatalf("expected a query line and an empty-query line, got %d", len(records))
	}
	if records[0].Message != `db: query ""` || records[1].Message != "db: empty query" {
		t.Fatalf("unexpected messages: %q %q", records[0].Message, records[1].Message)
	}
}

// libraryCalls exercises each solution with a failing and a retried statement through its v1 constructor.
var libraryCalls = map[string]func() error{
	"solution_slog":    func() error { client := logging.New(); _ = client.Query(""); return client.Query("flaky") },
	"solution_default": func() error { client := defaults.New(); _ = client.Query(""); return client.Query("flaky") },
	"solution_return":  func() error { client := returning.New(); _ = client.Query(""); return client.Query("flaky") },
}

// Valid means: with no logger configured the library emits nothing, and old callers compile.
func TestValidFlagsMatchSilenceByDefault(t *testing.T) {
	for directory, valid := range validFlags(t) {
		records := recordsFromGlobalLoggers(func() { _ = libraryCalls[directory]() })
		good := len(records) == 0 && compiles(t, directory, "example.com/db", oldConsumer)
		if good != valid {
			t.Errorf("%s: valid=%v but records=%d", directory, valid, len(records))
		}
	}
}

func TestInjectedLoggerReceivesLevelsAndErrorsAreReturned(t *testing.T) {
	var records []slog.Record
	client := logging.New(logging.WithLogger(slog.New(capture{&records})))
	if err := client.Query("flaky"); err != nil {
		t.Fatalf("the retry succeeds, got %v", err)
	}
	if err := client.Query(""); !errors.Is(err, logging.ErrEmpty) {
		t.Fatalf("empty query must be returned, got %v", err)
	}
	levels := []slog.Level{records[0].Level, records[1].Level, records[2].Level}
	want := []slog.Level{slog.LevelDebug, slog.LevelWarn, slog.LevelDebug}
	if len(records) != 3 || levels[0] != want[0] || levels[1] != want[1] || levels[2] != want[2] {
		t.Fatalf("want debug, warn, debug, got %v (%d records)", levels, len(records))
	}
	for _, record := range records {
		record.Attrs(func(attr slog.Attr) bool {
			if attr.Key == "sql" || attr.Value.String() == "flaky" {
				t.Errorf("statement text must not be logged by default: %v", attr)
			}
			return true
		})
		if record.Level >= slog.LevelError {
			t.Errorf("returned errors must not also be logged: %v", record.Message)
		}
	}
}

func TestReturnVariantHidesSuccessfulRetries(t *testing.T) {
	if err := returning.New().Query("flaky"); err != nil {
		t.Fatal("a successful retry returns nil")
	}
}
