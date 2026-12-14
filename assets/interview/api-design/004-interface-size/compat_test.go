package interfacesize_test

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

	"nerzal.github.io/interview/api-design/004-interface-size/solution_small"
)

// Consumer code written against problem/db.go. It must keep compiling against every valid solution.
var consumers = map[string]string{
	"fake with all ten methods": `package consumer
import (
	"strings"
	"time"
	db "example.com/db"
)
type fake struct{}
func (fake) Query(sql string) ([]string, error) { return nil, nil }
func (fake) Exec(sql string) error              { return nil }
func (fake) Prepare(sql string) (int, error)    { return 0, nil }
func (fake) Begin() error                       { return nil }
func (fake) Commit() error                      { return nil }
func (fake) Rollback() error                    { return nil }
func (fake) Ping() error                        { return nil }
func (fake) Stats() string                      { return "" }
func (fake) SetTimeout(time.Duration)           {}
func (fake) Close() error                       { return nil }
func Use() error { var out strings.Builder; return db.Export(fake{}, "q", &out) }`,
	"value from Open": `package consumer
import (
	"strings"
	db "example.com/db"
)
func Use() error { database := db.Open(); var out strings.Builder; return db.Export(database, "q", &out) }`,
	"Open stored in a func variable": `package consumer
import db "example.com/db"
var open func() db.Database = db.Open`,
}

// A test fake that implements only Query. Only a consumer-side interface accepts it.
const minimalFake = `package consumer
import (
	"strings"
	db "example.com/db"
)
type fake struct{}
func (fake) Query(sql string) ([]string, error) { return nil, nil }
func Use() error { var out strings.Builder; return db.Export(fake{}, "q", &out) }`

var (
	fileSet = token.NewFileSet()
	stdlib  = importer.ForCompiler(fileSet, "source", nil)
)

type libraryImporter struct{ library *types.Package }

func (i libraryImporter) Import(path string) (*types.Package, error) {
	if path == "example.com/db" {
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
	library, err := (&types.Config{Importer: stdlib}).Check("example.com/db", fileSet, files, nil)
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

func solutionFlags(t *testing.T) map[string]bool {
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
	for _, current := range content.Steps {
		for _, item := range current.Choices {
			flags[filepath.Dir(item.File)] = item.Valid
		}
	}
	return flags
}

func TestValidFlagsMatchCompiler(t *testing.T) {
	for name, source := range consumers {
		if !compiles(t, "problem", source) {
			t.Errorf("baseline: consumer %q must compile against problem/", name)
		}
	}
	for directory, valid := range solutionFlags(t) {
		for name, source := range consumers {
			if got := compiles(t, directory, source); got != valid && valid {
				t.Errorf("%s is valid but breaks consumer %q", directory, name)
			}
		}
		allCompile := true
		for _, source := range consumers {
			allCompile = allCompile && compiles(t, directory, source)
		}
		if allCompile != valid {
			t.Errorf("%s: valid=%v but all consumers compile=%v", directory, valid, allCompile)
		}
	}
}

func TestOnlyConsumerSideInterfaceAcceptsMinimalFake(t *testing.T) {
	want := map[string]bool{"problem": false, "solution_concrete": false, "solution_small": true, "solution_return": true}
	for directory, expected := range want {
		if got := compiles(t, directory, minimalFake); got != expected {
			t.Errorf("%s: minimal fake compiles=%v, want %v", directory, got, expected)
		}
	}
}

func TestExportWritesRows(t *testing.T) {
	var out strings.Builder
	if err := solution_small.Export(solution_small.New(), "select 1", &out); err != nil || out.String() != "select 1" {
		t.Fatalf("out=%q err=%v", out.String(), err)
	}
}
