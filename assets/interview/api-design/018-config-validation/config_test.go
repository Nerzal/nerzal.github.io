package configvalidation_test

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
	"testing"
	"time"

	problem "nerzal.github.io/interview/api-design/018-config-validation/problem"
	defaults "nerzal.github.io/interview/api-design/018-config-validation/solution_defaults"
	first "nerzal.github.io/interview/api-design/018-config-validation/solution_first"
	open "nerzal.github.io/interview/api-design/018-config-validation/solution_open"
)

// v1 callers build the client with New and expect a single return value.
const oldConsumer = `package consumer
import db "example.com/db"
func Use() error {
	client := db.New(db.Config{Addr: "localhost:5432"})
	return client.Query("SELECT 1")
}`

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

func TestProblemReportsLateAndOnlyOneProblem(t *testing.T) {
	client := problem.New(problem.Config{Timeout: -time.Second, MaxConns: -1}) // three mistakes, no error here
	err := client.Query("SELECT 1")
	if !errors.Is(err, problem.ErrNoAddr) || errors.Is(err, problem.ErrBadTimeout) || errors.Is(err, problem.ErrBadMaxConns) {
		t.Fatalf("expected only the first problem at the first query, got %v", err)
	}
}

type outcome struct {
	problems       []bool // ErrNoAddr, ErrBadTimeout, ErrBadMaxConns found in the Open error
	openedZeroOK   bool   // a config with only Addr set must open
	failsAtOpen    bool
	silentlyOpened bool
}

func inspect(err error, sentinels ...error) []bool {
	found := make([]bool, len(sentinels))
	for index, sentinel := range sentinels {
		found[index] = errors.Is(err, sentinel)
	}
	return found
}

var outcomes = map[string]outcome{
	"solution_open": func() outcome {
		_, err := open.Open(open.Config{Timeout: -time.Second, MaxConns: -1})
		_, okErr := open.Open(open.Config{Addr: "localhost:5432"})
		return outcome{inspect(err, open.ErrNoAddr, open.ErrBadTimeout, open.ErrBadMaxConns), okErr == nil, err != nil, err == nil}
	}(),
	"solution_first": func() outcome {
		_, err := first.Open(first.Config{Timeout: -time.Second, MaxConns: -1})
		_, okErr := first.Open(first.Config{Addr: "localhost:5432"})
		return outcome{inspect(err, first.ErrNoAddr, first.ErrBadTimeout, first.ErrBadMaxConns), okErr == nil, err != nil, err == nil}
	}(),
	"solution_defaults": func() outcome {
		_, err := defaults.Open(defaults.Config{Timeout: -time.Second, MaxConns: -1})
		_, okErr := defaults.Open(defaults.Config{Addr: "localhost:5432"})
		return outcome{inspect(err, defaults.ErrNoAddr, defaults.ErrBadTimeout, defaults.ErrBadMaxConns), okErr == nil, err != nil, err == nil}
	}(),
}

// Valid means: failure at construction, every problem reported, old callers compile.
func TestValidFlagsMatchValidation(t *testing.T) {
	for directory, valid := range validFlags(t) {
		result := outcomes[directory]
		all := len(result.problems) == 3 && result.problems[0] && result.problems[1] && result.problems[2]
		good := result.failsAtOpen && all && result.openedZeroOK && compiles(t, directory, "example.com/db", oldConsumer)
		if good != valid {
			t.Errorf("%s: valid=%v but result=%+v", directory, valid, result)
		}
	}
}

func TestJoinedErrorUnwrapsToEveryProblem(t *testing.T) {
	_, err := open.Open(open.Config{Timeout: -time.Second, MaxConns: -1})
	joined, ok := err.(interface{ Unwrap() []error })
	if !ok || len(joined.Unwrap()) != 3 {
		t.Fatalf("expected an errors.Join result with three errors, got %T %v", err, err)
	}
	if !errors.Is(first.ErrNoAddr, first.ErrNoAddr) || outcomes["solution_first"].problems[1] {
		t.Fatal("the first-error variant must hide the other two problems")
	}
	if !outcomes["solution_defaults"].silentlyOpened {
		t.Fatal("the defaults variant opens a client from an invalid config without any error")
	}
}
