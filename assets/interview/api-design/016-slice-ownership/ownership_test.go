package sliceownership_test

import (
	"encoding/json"
	"go/ast"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"os"
	"path/filepath"
	"slices"
	"testing"

	problem "nerzal.github.io/interview/api-design/016-slice-ownership/problem"
	clone "nerzal.github.io/interview/api-design/016-slice-ownership/solution_clone"
	docs "nerzal.github.io/interview/api-design/016-slice-ownership/solution_docs"
	iterating "nerzal.github.io/interview/api-design/016-slice-ownership/solution_iter"
)

// A v1 caller sorts the slice it got and fills the map it got.
const oldConsumer = `package consumer
import (
	"sort"
	db "example.com/db"
)
func Use(r *db.Registry) int {
	hosts := r.Hosts()
	sort.Strings(hosts)
	labels := r.Labels()
	labels["zone"] = "a"
	return len(hosts) + len(labels)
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

func TestProblemCallerCorruptsInternalState(t *testing.T) {
	hosts, labels := []string{"b", "a"}, map[string]string{"zone": "x"}
	registry := problem.NewRegistry(hosts, labels)

	registry.Hosts()[0] = "evil" // writing into the returned slice
	if got := registry.Hosts()[0]; got != "evil" {
		t.Fatalf("expected the corruption to be visible, got %q", got)
	}
	registry.Labels()["zone"] = "evil"
	hosts[1] = "changed" // the caller's own slice is still the registry's storage
	if registry.Labels()["zone"] != "evil" || registry.Hosts()[1] != "changed" {
		t.Fatal("expected map and constructor aliasing too")
	}
}

// intact reports whether the registry survives writes through every slice and map that crosses its boundary.
var intact = map[string]func() bool{
	"solution_clone": func() bool {
		hosts, labels := []string{"b", "a"}, map[string]string{"zone": "x"}
		registry := clone.NewRegistry(hosts, labels)
		registry.Hosts()[0] = "evil"
		registry.Labels()["zone"] = "evil"
		hosts[1], labels["zone"] = "changed", "changed"
		return slices.Equal(registry.Hosts(), []string{"b", "a"}) && registry.Labels()["zone"] == "x"
	},
	"solution_iter": func() bool {
		hosts, labels := []string{"b", "a"}, map[string]string{"zone": "x"}
		registry := iterating.NewRegistry(hosts, labels)
		hosts[1], labels["zone"] = "changed", "changed"
		return slices.Equal(slices.Collect(registry.Hosts()), []string{"b", "a"})
	},
	"solution_docs": func() bool {
		hosts := []string{"b", "a"}
		registry := docs.NewRegistry(hosts, map[string]string{"zone": "x"})
		registry.Hosts()[0] = "evil"
		return slices.Equal(registry.Hosts(), []string{"b", "a"})
	},
}

// Valid means: callers cannot corrupt the registry, and the old consumer still compiles.
func TestValidFlagsMatchOwnership(t *testing.T) {
	for directory, valid := range validFlags(t) {
		good := intact[directory]() && compiles(t, directory, "example.com/db", oldConsumer)
		if good != valid {
			t.Errorf("%s: valid=%v but intact+compatible=%v", directory, valid, good)
		}
	}
}

func TestIteratorVersionBreaksOldCallers(t *testing.T) {
	if compiles(t, "solution_iter", "example.com/db", oldConsumer) || !intact["solution_iter"]() {
		t.Fatal("the iterator API is safe, but sort.Strings(r.Hosts()) no longer compiles")
	}
}
