package naming_test

import (
	"encoding/json"
	"go/ast"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

const oldConsumer = `package consumer

import (
	"time"

	db "example.com/db"
)

func Use() (string, time.Duration, int) {
	client := db.DBNewClient("localhost:5432")
	client.SetTimeout(time.Second)
	return client.GetUrl(), client.GetTimeout(), db.MAX_RETRIES
}`

const newConsumer = `package consumer

import (
	"time"

	db "example.com/db"
)

func Use() (string, time.Duration, int) {
	client := db.NewClient("localhost:5432")
	client.SetTimeout(time.Second)
	return client.URL(), client.Timeout(), db.MaxRetries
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

// Code Review Comments "Initialisms" and Effective Go "Getters", "MixedCaps", "Package names".
var (
	badInitialism = regexp.MustCompile(`(Url|Id|Http|Api|Json|Sql)([A-Z]|$)`)
	getterPrefix  = regexp.MustCompile(`^Get[A-Z]`)
)

func violations(file *ast.File, packageName string) []string {
	var found []string
	check := func(name string, doc *ast.CommentGroup) {
		if !ast.IsExported(name) || strings.Contains(doc.Text(), "Deprecated:") {
			return
		}
		if strings.Contains(name, "_") || badInitialism.MatchString(name) || getterPrefix.MatchString(name) ||
			strings.HasPrefix(strings.ToLower(name), packageName) {
			found = append(found, name)
		}
	}
	for _, declaration := range file.Decls {
		switch typed := declaration.(type) {
		case *ast.FuncDecl:
			check(typed.Name.Name, typed.Doc)
		case *ast.GenDecl:
			for _, spec := range typed.Specs {
				if value, ok := spec.(*ast.ValueSpec); ok {
					for _, name := range value.Names {
						check(name.Name, typed.Doc)
					}
				}
			}
		}
	}
	return found
}

func TestNamingRuleFlagsProblemAndPassesSolutions(t *testing.T) {
	want := map[string]bool{"problem": true, "solution_deprecate": false, "solution_rename": false, "solution_v2": false}
	for directory, flagged := range want {
		var all []string
		for _, file := range parseDirectory(t, directory) {
			all = append(all, violations(file, "db")...)
		}
		if (len(all) > 0) != flagged {
			t.Errorf("%s: violations %v, flagged want %v", directory, all, flagged)
		}
		if directory == "problem" && len(all) != 4 {
			t.Errorf("problem should break the rule four times, got %v", all)
		}
	}
}

func TestOldCallersKeepCompilingOnlyWhenOldNamesStay(t *testing.T) {
	flags := validFlags(t)
	wantOld := map[string]bool{"solution_deprecate": true, "solution_rename": false}
	for directory, valid := range flags {
		if directory == "solution_v2" {
			continue
		}
		oldWorks := compiles(t, directory, "example.com/db", oldConsumer)
		if oldWorks != wantOld[directory] || oldWorks != valid {
			t.Errorf("%s: old consumer compiles=%v valid=%v", directory, oldWorks, valid)
		}
		if !compiles(t, directory, "example.com/db", newConsumer) {
			t.Errorf("%s: idiomatic consumer must compile", directory)
		}
	}
}

// v2 is a new import path: v1 users are untouched, v2 users opt in with the idiomatic names.
func TestV2HasNewNamesAndIsASeparateImportPath(t *testing.T) {
	v2 := func(source string) string {
		return strings.ReplaceAll(source, `"example.com/db"`, `"example.com/db/v2"`)
	}
	if !compiles(t, "solution_v2", "example.com/db/v2", v2(newConsumer)) || compiles(t, "solution_v2", "example.com/db/v2", v2(oldConsumer)) {
		t.Fatal("v2 must offer the new names only")
	}
	if !compiles(t, "problem", "example.com/db", oldConsumer) || !validFlags(t)["solution_v2"] {
		t.Fatal("v1 stays as it is and the v2 choice is flagged valid")
	}
}
