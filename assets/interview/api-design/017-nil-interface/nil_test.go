package nilinterface_test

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

	problem "nerzal.github.io/interview/api-design/017-nil-interface/problem"
	check "nerzal.github.io/interview/api-design/017-nil-interface/solution_check"
	concrete "nerzal.github.io/interview/api-design/017-nil-interface/solution_concrete"
	nilfix "nerzal.github.io/interview/api-design/017-nil-interface/solution_nil"
)

// Existing callers store Exec in a func(string) error and compare the result with nil.
const oldConsumer = `package consumer
import db "example.com/db"
func Use(c *db.Client) bool {
	var run func(string) error = c.Exec
	return run("SELECT 1") == nil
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

func panics(run func()) (panicked bool) {
	defer func() { panicked = recover() != nil }()
	run()
	return false
}

func TestProblemSuccessLooksLikeFailure(t *testing.T) {
	var err error = (&problem.Client{}).Exec("SELECT 1") // a successful statement
	if err == nil {
		t.Fatal("expected the typed nil pointer to make the interface non-nil")
	}
	if !panics(func() { _ = err.Error() }) {
		t.Fatal("calling Error on the nil *QueryError dereferences a nil pointer")
	}
	raw, _ := json.Marshal((&problem.Client{}).Query("SELECT 2"))
	if string(raw) != `{"rows":null}` {
		t.Fatalf("a nil slice encodes as null, got %s", raw)
	}
}

// Both facts must hold for an exercise solution to be valid: success is a nil error, and no rows encode as [].
var behaviour = map[string]struct {
	successIsNil bool
	emptyJSON    string
}{
	"solution_nil": {
		func() bool { var err error = (&nilfix.Client{}).Exec("SELECT 1"); return err == nil }(),
		string(must(json.Marshal((&nilfix.Client{}).Query("SELECT 2")))),
	},
	"solution_concrete": {
		func() bool { var err error = (&concrete.Client{}).Exec("SELECT 1"); return err == nil }(),
		string(must(json.Marshal((&concrete.Client{}).Query("SELECT 2")))),
	},
	"solution_check": {
		func() bool { var err error = (&check.Client{}).Exec("SELECT 1"); return err == nil }(),
		string(must(json.Marshal((&check.Client{}).Query("SELECT 2")))),
	},
}

func must(raw []byte, err error) []byte {
	if err != nil {
		panic(err)
	}
	return raw
}

func TestValidFlagsMatchBehaviourAndCompatibility(t *testing.T) {
	for directory, valid := range validFlags(t) {
		got := behaviour[directory].successIsNil && behaviour[directory].emptyJSON == `{"rows":[]}` &&
			compiles(t, directory, "example.com/db", oldConsumer)
		if got != valid {
			t.Errorf("%s: valid=%v but nil error=%v json=%s compiles=%v", directory, valid, behaviour[directory].successIsNil,
				behaviour[directory].emptyJSON, compiles(t, directory, "example.com/db", oldConsumer))
		}
	}
}

// Returning the concrete type is the same trap one assignment later, and it changes the method's type.
func TestConcreteReturnBreaksFuncVariablesAndKeepsTheTrap(t *testing.T) {
	if compiles(t, "solution_concrete", "example.com/db", oldConsumer) || behaviour["solution_concrete"].successIsNil {
		t.Fatal("expected a compile error for func(string) error and a non-nil error after assignment")
	}
	if !check.IsNil((&check.Client{}).Exec("SELECT 1")) {
		t.Fatal("IsNil sees through the typed nil")
	}
}
