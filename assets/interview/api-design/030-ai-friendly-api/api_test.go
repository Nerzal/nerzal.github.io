package aifriendlyapi_test

import (
	"context"
	"go/ast"
	"go/parser"
	"go/types"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	problem "nerzal.github.io/interview/api-design/030-ai-friendly-api/problem"
	many "nerzal.github.io/interview/api-design/030-ai-friendly-api/solution_many"
	options "nerzal.github.io/interview/api-design/030-ai-friendly-api/solution_options"
	request "nerzal.github.io/interview/api-design/030-ai-friendly-api/solution_request"
)

// surface is what a human or an agent finds when reading the exported API.
type surface struct {
	entryPoints []string // exported functions and methods that run a query
	stringly    []string // parameters typed as map[string]... or ...any
}

func exportedSurface(t *testing.T, directory string) surface {
	t.Helper()
	library, err := (&types.Config{Importer: stdlib}).Check("example.com/db", fileSet, parseDirectory(t, directory), nil)
	if err != nil {
		t.Fatal(err)
	}
	var found surface
	inspect := func(name string, signature *types.Signature) {
		if strings.HasPrefix(name, "Query") || strings.HasPrefix(name, "Run") || strings.HasPrefix(name, "Do") || strings.HasPrefix(name, "Exec") {
			found.entryPoints = append(found.entryPoints, name)
		}
		for index := range signature.Params().Len() {
			parameter := signature.Params().At(index)
			text := types.TypeString(parameter.Type(), nil)
			if strings.HasPrefix(text, "map[string]") || text == "[]any" && signature.Variadic() {
				found.stringly = append(found.stringly, name+"("+parameter.Name()+" "+text+")")
			}
		}
	}
	for _, name := range library.Scope().Names() {
		object := library.Scope().Lookup(name)
		if !object.Exported() {
			continue
		}
		switch typed := object.(type) {
		case *types.Func:
			inspect(name, typed.Type().(*types.Signature))
		case *types.TypeName:
			methods := types.NewMethodSet(types.NewPointer(typed.Type()))
			for index := range methods.Len() {
				method := methods.At(index).Obj().(*types.Func)
				if method.Exported() {
					inspect(method.Name(), method.Type().(*types.Signature))
				}
			}
		}
	}
	return found
}

// hasRunnableExample reports whether a _test.go file in directory has an Example function with an Output comment.
func hasRunnableExample(t *testing.T, directory string) bool {
	t.Helper()
	paths, _ := filepath.Glob(filepath.Join(directory, "*_test.go"))
	for _, path := range paths {
		raw, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		file, err := parser.ParseFile(fileSet, path, raw, parser.ParseComments)
		if err != nil {
			t.Fatal(err)
		}
		for _, declaration := range file.Decls {
			if function, ok := declaration.(*ast.FuncDecl); ok && strings.HasPrefix(function.Name.Name, "Example") && strings.Contains(string(raw), "// Output:") {
				return true
			}
		}
	}
	return false
}

// misuseErrors calls each API with a timeout that lacks a unit and returns what it says.
var misuseErrors = map[string]func() error{
	"solution_options": func() error {
		_, err := options.New().Query(context.Background(), "SELECT 1", options.WithTimeout(5))
		return err
	},
	"solution_request": func() error {
		_, err := request.New().Query(context.Background(), request.Request{SQL: "SELECT 1", Timeout: 5})
		return err
	},
	"solution_many": func() error {
		_, err := many.New().QueryWithTimeout(context.Background(), "SELECT 1", 5)
		return err
	},
}

func errorTellsTheFix(err error) bool {
	return err != nil && strings.Contains(err.Error(), "5 * time.Second")
}

// Valid means: one obvious way to run a query, no stringly-typed options, an example that runs, and errors that say how to fix.
func TestValidFlagsMatchAgentFriendliness(t *testing.T) {
	for directory, valid := range validFlags(t) {
		found := exportedSurface(t, directory)
		good := len(found.entryPoints) == 1 && len(found.stringly) == 0 && hasRunnableExample(t, directory) && errorTellsTheFix(misuseErrors[directory]())
		if good != valid {
			t.Errorf("%s: valid=%v but entry points %v, stringly %v, example %v", directory, valid, found.entryPoints, found.stringly, hasRunnableExample(t, directory))
		}
	}
}

func TestProblemIsStringlyTypedAndSilent(t *testing.T) {
	client := problem.New()
	_, err := client.Do("query", map[string]string{"timeout": "5"})
	if err == nil || strings.Contains(err.Error(), "time.Second") || strings.Contains(err.Error(), "5s") {
		t.Fatalf("the error names no fix, got %v", err)
	}
	if _, err := client.Do("query", map[string]string{"timout": "5s", "retries": "two"}); err == nil {
		t.Fatal("the bad retries value must still fail")
	}
	if _, err := client.Do("query", map[string]string{"timout": "5s"}); err != nil {
		t.Fatal("a misspelled key is silently ignored, so the call succeeds without the timeout")
	}
	if found := exportedSurface(t, "problem"); len(found.stringly) != 1 {
		t.Fatalf("the problem takes a map of options, got %v", found.stringly)
	}
}

func TestOptionsErrorsNameTheFixAndEmptyQueryHasAnExample(t *testing.T) {
	_, err := options.New().Query(context.Background(), "")
	if err == nil || !strings.Contains(err.Error(), `Query(ctx, "SELECT 1")`) {
		t.Fatalf("the empty-query error must show a working call, got %v", err)
	}
	if _, err := options.New().Query(context.Background(), "SELECT 1", options.WithRetries(-1)); err == nil || !strings.Contains(err.Error(), "WithRetries(0)") {
		t.Fatalf("a negative retry count must point to WithRetries(0), got %v", err)
	}
	if _, err := options.New().Query(context.Background(), "SELECT 1", options.WithTimeout(2*time.Second)); err != nil {
		t.Fatal(err)
	}
}

func TestEveryExportedQueryNameIsListed(t *testing.T) {
	got := exportedSurface(t, "solution_many").entryPoints
	slices.Sort(got)
	want := []string{"Query", "QueryContext", "QueryWithRetries", "QueryWithTimeout", "RunQuery"}
	if !slices.Equal(got, want) {
		t.Fatalf("want %v, got %v", want, got)
	}
}
