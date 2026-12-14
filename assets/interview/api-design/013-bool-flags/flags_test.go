package boolflags_test

import (
	"encoding/json"
	"go/ast"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"os"
	"path/filepath"
	"strings"
	"testing"

	problem "nerzal.github.io/interview/api-design/013-bool-flags/problem"
	options "nerzal.github.io/interview/api-design/013-bool-flags/solution_options"
)

// Old callers pass literals, or a bool they computed at run time.
const oldLiterals = `package consumer
import db "example.com/db"
func Use(c *db.Client) string { return c.Query("q", true, false) }`

const oldVariable = `package consumer
import db "example.com/db"
func Use(c *db.Client, wantAsync bool) string { return c.Query("q", wantAsync, true) }`

// Each solution's own way to ask for async and retry together.
var both = map[string]string{
	"solution_options": `package consumer
import db "example.com/db"
func Use(c *db.Client) string { return c.QueryWith("q", db.Async(), db.Retry()) }`,
	"solution_typed": `package consumer
import db "example.com/db"
func Use(c *db.Client) string { return c.Query("q", db.Asynchronous, db.Retrying) }`,
	"solution_methods": `package consumer
import db "example.com/db"
func Use(c *db.Client) string { return c.QueryAsyncWithRetry("q") }`,
}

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

func TestProblemSwapsFlagsSilently(t *testing.T) {
	client := problem.New()
	// Same types, swapped meaning: the compiler cannot tell the two calls apart.
	if client.Query("q", true, false) == client.Query("q", false, true) {
		t.Fatal("the swapped calls behave differently, but both compile")
	}
}

func TestOptionsKeepOldBehaviour(t *testing.T) {
	client, old := options.New(), problem.New()
	for _, flags := range [][2]bool{{false, false}, {true, false}, {false, true}, {true, true}} {
		if client.Query("q", flags[0], flags[1]) != old.Query("q", flags[0], flags[1]) {
			t.Errorf("wrapper changed behaviour for %v", flags)
		}
	}
	if client.QueryWith("q", options.Async(), options.Retry()) != old.Query("q", true, true) {
		t.Fatal("options must mean the same as the flags")
	}
}

// Valid means: every old caller still compiles and both settings can be requested by name.
func TestValidFlagsMatchCompatibility(t *testing.T) {
	counted := 0
	for directory, valid := range validFlags(t) {
		literals := compiles(t, directory, "example.com/db", oldLiterals)
		variable := compiles(t, directory, "example.com/db", oldVariable)
		named := compiles(t, directory, "example.com/db", both[directory])
		if got := literals && variable && named; got != valid {
			t.Errorf("%s: literals=%v variable=%v named=%v but valid=%v", directory, literals, variable, named, valid)
		}
		counted++
	}
	if counted != 3 {
		t.Fatalf("expected 3 choices, got %d", counted)
	}
}

// A typed bool still accepts the literals true and false, but not a plain bool variable.
func TestTypedBoolBreaksVariableCallers(t *testing.T) {
	if !compiles(t, "solution_typed", "example.com/db", oldLiterals) || compiles(t, "solution_typed", "example.com/db", oldVariable) {
		t.Fatal("expected literals to compile and bool variables to fail")
	}
}

// Two flags have four combinations. Separate methods cover one flag each, so the pair needs a third method.
func TestSeparateMethodsDoNotScale(t *testing.T) {
	library, err := (&types.Config{Importer: stdlib}).Check("example.com/db", fileSet, parseDirectory(t, "solution_methods"), nil)
	if err != nil {
		t.Fatal(err)
	}
	named := library.Scope().Lookup("Client").Type()
	set := types.NewMethodSet(types.NewPointer(named))
	queryVariants := 0
	for method := range set.Methods() {
		if strings.HasPrefix(method.Obj().Name(), "Query") && method.Obj().Name() != "Query" {
			queryVariants++
		}
	}
	if queryVariants != 2 {
		t.Fatalf("expected 2 variants for 3 non-default combinations, got %d", queryVariants)
	}
}
