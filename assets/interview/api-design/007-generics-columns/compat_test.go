package genericscolumns_test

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

	"nerzal.github.io/interview/api-design/007-generics-columns/solution_generic"
)

// Consumer written against problem/column.go. It must keep compiling against a valid solution.
const oldConsumer = `package consumer
import col "example.com/col"
func Use() error {
	column := col.NewColumn("id", "int64")
	if err := column.Append(int64(1)); err != nil {
		return err
	}
	var value any = column.Row(0)
	_ = value
	return nil
}`

// A type outside the supported set must be rejected by the compiler, not at run time.
// CONSTRUCTOR is replaced with the solution's generic constructor.
const unsupportedType = `package consumer
import col "example.com/col"
var _ = col.CONSTRUCTOR[chan int]("x")`

const wrongValueType = `package consumer
import col "example.com/col"
func Use() { column := col.NewTypedColumn[int64]("id"); column.Append("not a number") }`

const namedType = `package consumer
import col "example.com/col"
type UserID int64
func Use() { column := col.NewTypedColumn[UserID]("id"); column.Append(UserID(7)) }`

var (
	fileSet = token.NewFileSet()
	stdlib  = importer.ForCompiler(fileSet, "source", nil)
)

type libraryImporter struct{ library *types.Package }

func (i libraryImporter) Import(path string) (*types.Package, error) {
	if path == "example.com/col" {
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
	library, err := (&types.Config{Importer: stdlib}).Check("example.com/col", fileSet, files, nil)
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

// valid = old code still compiles AND unsupported element types are rejected at compile time.
func TestValidFlagsMatchCompiler(t *testing.T) {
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
	constructors := map[string]string{"solution_generic": "NewTypedColumn", "solution_any": "NewTypedColumn", "solution_replace": "NewColumn"}
	for _, current := range content.Steps {
		for _, item := range current.Choices {
			directory := filepath.Dir(item.File)
			oldCompiles := compiles(t, directory, oldConsumer)
			rejectsUnsupported := !compiles(t, directory, strings.ReplaceAll(unsupportedType, "CONSTRUCTOR", constructors[directory]))
			if got := oldCompiles && rejectsUnsupported; got != item.Valid {
				t.Errorf("%s: valid=%v but oldCompiles=%v rejectsUnsupported=%v", directory, item.Valid, oldCompiles, rejectsUnsupported)
			}
		}
	}
}

func TestTypedColumnCatchesMistakesAtCompileTime(t *testing.T) {
	if compiles(t, "solution_generic", wrongValueType) {
		t.Error("Append(string) on a TypedColumn[int64] must not compile")
	}
	if !compiles(t, "solution_generic", namedType) {
		t.Error("~int64 must admit a named type such as UserID")
	}
}

func TestMixedColumnsGoThroughTheInterface(t *testing.T) {
	ids := solution_generic.NewTypedColumn[int64]("id")
	names := solution_generic.NewTypedColumn[string]("name")
	ids.Append(1)
	ids.Append(2)
	names.Append("a")
	if got := solution_generic.Summary(ids, names); got != "id=2,name=1" {
		t.Fatalf("summary = %q", got)
	}
	if ids.Row(1) != 2 {
		t.Fatal("Row must return the typed value without an assertion")
	}
}

func TestLegacyColumnStillChecksAtRuntimeOnly(t *testing.T) {
	column := solution_generic.NewColumn("id", "int64")
	if err := column.Append("oops"); err == nil {
		t.Fatal("legacy Append must still report wrong types at run time")
	}
	if err := solution_generic.NewColumn("x", "float64").Append(struct{}{}); err != nil {
		t.Fatal("an unknown kind is silently accepted in v1")
	}
}
