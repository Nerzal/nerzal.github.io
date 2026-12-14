package mutableglobals_test

import (
	"encoding/json"
	"go/ast"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"os"
	"path/filepath"
	"testing"
	"time"

	problem "nerzal.github.io/interview/api-design/015-mutable-globals/problem"
	docs "nerzal.github.io/interview/api-design/015-mutable-globals/solution_docs"
	mutex "nerzal.github.io/interview/api-design/015-mutable-globals/solution_mutex"
	options "nerzal.github.io/interview/api-design/015-mutable-globals/solution_options"
)

const readsDefault = `package consumer
import db "example.com/db"
var _ = db.DefaultTimeout`

const assignsDefault = `package consumer
import db "example.com/db"
import "time"
func Use() { db.DefaultTimeout = time.Second }`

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

// exportedVariables lists the package-level variables any importer can assign.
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

// Deterministic on purpose: one goroutine, fixed order, so the proof does not depend on -race or scheduling.
func TestProblemSettingLeaksIntoEveryOtherUser(t *testing.T) {
	original := problem.DefaultTimeout
	t.Cleanup(func() { problem.DefaultTimeout = original })

	problem.DefaultTimeout = time.Second // "test A" wants a short timeout
	if got := problem.NewClient().Timeout(); got != time.Second {
		t.Fatalf("test B's fresh client sees %v, want the leaked 1s", got)
	}
	if problem.Query("q") != "q (timeout 5s)" {
		t.Fatal("Default was built at package init, so it ignores the change: the global is inconsistent too")
	}
	if got := exportedVariables(t, "problem"); len(got) != 2 {
		t.Fatalf("problem should export two mutable variables, got %v", got)
	}
}

// leaks reports whether a setting made for one caller shows up in an unrelated client.
var leaks = map[string]func() bool{
	"solution_options": func() bool {
		_ = options.NewClient(options.WithTimeout(time.Second))
		return options.NewClient().Timeout() != options.DefaultTimeout
	},
	"solution_mutex": func() bool {
		mutex.SetDefaultTimeout(time.Second)
		defer mutex.SetDefaultTimeout(5 * time.Second)
		return mutex.NewClient().Timeout() == time.Second
	},
	"solution_docs": func() bool {
		original := docs.DefaultTimeout
		defer func() { docs.DefaultTimeout = original }()
		docs.DefaultTimeout = time.Second
		return docs.NewClient().Timeout() == time.Second
	},
}

func TestValidFlagsMatchIsolation(t *testing.T) {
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
	for _, step := range content.Steps {
		for _, item := range step.Choices {
			directory := filepath.Dir(item.File)
			isolated := !leaks[directory]() && len(exportedVariables(t, directory)) == 0
			if isolated != item.Valid {
				t.Errorf("%s: valid=%v but isolated=%v", directory, item.Valid, isolated)
			}
		}
	}
}

// The valid fix removes the assignable variable, so a caller who still writes to it gets a compile error
// instead of a silent process-wide change. Reading the value keeps compiling.
func TestOptionsTurnSilentMutationIntoCompileError(t *testing.T) {
	if !compiles(t, "solution_options", "example.com/db", readsDefault) || compiles(t, "solution_options", "example.com/db", assignsDefault) {
		t.Fatal("reading must compile and assigning must not")
	}
	for _, directory := range []string{"problem", "solution_docs"} {
		if !compiles(t, directory, "example.com/db", assignsDefault) {
			t.Errorf("%s keeps the assignable variable", directory)
		}
	}
}

func TestOptionsAreIndependentPerClient(t *testing.T) {
	short, standard := options.NewClient(options.WithTimeout(time.Second)), options.NewClient()
	if short.Timeout() != time.Second || standard.Timeout() != options.DefaultTimeout {
		t.Fatal("per-client settings must not affect other clients")
	}
}
