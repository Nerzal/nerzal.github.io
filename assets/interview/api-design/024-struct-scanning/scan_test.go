package structscanning_test

import (
	"go/ast"
	"go/parser"
	"go/types"
	"strings"
	"testing"

	problem "nerzal.github.io/interview/api-design/024-struct-scanning/problem"
	generic "nerzal.github.io/interview/api-design/024-struct-scanning/solution_generic"
	order "nerzal.github.io/interview/api-design/024-struct-scanning/solution_order"
	tags "nerzal.github.io/interview/api-design/024-struct-scanning/solution_tags"
)

// v1 callers use the positional Scan.
const oldConsumer = `package consumer
import s "example.com/scan"
func Use(r *s.Rows) (int64, string, error) {
	var id int64
	var name string
	err := r.Scan(&id, &name)
	return id, name, err
}`

type user struct {
	ID   int64  `db:"id"`
	Name string `db:"name"`
	City string `db:"city"`
}

type hidden struct {
	name string `db:"name"`
}

var (
	// The SELECT list changed order: city comes before name, while the struct declares Name first.
	reordered = []string{"id", "city", "name"}
	values    = []any{int64(7), "Berlin", "Ada"}
	want      = user{ID: 7, Name: "Ada", City: "Berlin"}
)

// scanner is one library variant seen through the same three operations.
type scanner struct {
	reordered func() (user, error)
	unknown   func() error
	notStruct func() error
}

func capture(t *testing.T, call func() error) (err error) {
	t.Helper()
	defer func() {
		if recovered := recover(); recovered != nil {
			t.Errorf("library panicked: %v", recovered)
		}
	}()
	return call()
}

// good means: reordering is handled, an unknown column and a bad destination are errors that name the problem.
func (s scanner) good(t *testing.T) bool {
	t.Helper()
	got, err := s.reordered()
	unknown := capture(t, s.unknown)
	bad := capture(t, s.notStruct)
	return err == nil && got == want && unknown != nil && strings.Contains(unknown.Error(), `"zip"`) && bad != nil
}

var scanners = map[string]scanner{
	"solution_tags": {
		reordered: func() (user, error) {
			var u user
			return u, tags.NewRows(reordered, values).ScanStruct(&u)
		},
		unknown:   func() error { var u user; return tags.NewRows([]string{"zip"}, []any{"10115"}).ScanStruct(&u) },
		notStruct: func() error { return tags.NewRows(reordered, values).ScanStruct(user{}) },
	},
	"solution_generic": {
		reordered: func() (user, error) { return generic.NewRows(reordered, values).ScanStruct[user]() },
		unknown: func() error {
			_, err := generic.NewRows([]string{"zip"}, []any{"10115"}).ScanStruct[user]()
			return err
		},
		notStruct: func() error { _, err := generic.NewRows(reordered, values).ScanStruct[int](); return err },
	},
	"solution_order": {
		reordered: func() (user, error) {
			var u user
			return u, order.NewRows(reordered, values).ScanStruct(&u)
		},
		unknown:   func() error { var u user; return order.NewRows([]string{"zip"}, []any{"10115"}).ScanStruct(&u) },
		notStruct: func() error { return order.NewRows(reordered, values).ScanStruct(user{}) },
	},
}

func TestProblemPanicsOnBadInput(t *testing.T) {
	rows := problem.NewRows([]string{"id", "name"}, []any{int64(1), "Ada"})
	for name, call := range map[string]func(){
		"too few destinations": func() { var id int64; _ = rows.Scan(&id) },
		"wrong type":           func() { var name int64; var other int64; _ = rows.Scan(&name, &other) },
	} {
		func() {
			defer func() {
				if recover() == nil {
					t.Errorf("%s: expected the problem version to panic", name)
				}
			}()
			call()
		}()
	}
}

func TestTagsRejectsTaggedUnexportedFields(t *testing.T) {
	var h hidden
	err := tags.NewRows([]string{"name"}, []any{"Ada"}).ScanStruct(&h)
	if err == nil || !strings.Contains(err.Error(), "unexported") {
		t.Fatalf("a db tag on an unexported field must be an error, got %v", err)
	}
}

func TestOrderVariantSilentlySwapsValues(t *testing.T) {
	var u user
	if err := order.NewRows(reordered, values).ScanStruct(&u); err != nil || u == want || u.Name != "Berlin" {
		t.Fatalf("field order maps city into Name without an error, got %+v, %v", u, err)
	}
}

func TestPositionalScanStillCompilesAndReportsMismatches(t *testing.T) {
	for _, directory := range []string{"solution_tags", "solution_generic", "solution_order"} {
		if !compiles(t, directory, "example.com/scan", oldConsumer) {
			t.Errorf("%s: v1 positional Scan no longer compiles", directory)
		}
	}
	var id int64
	if err := tags.NewRows([]string{"id", "name"}, []any{int64(1), "Ada"}).Scan(&id); err == nil {
		t.Fatal("a count mismatch must be an error, not a panic")
	}
}

// Valid means: column order does not matter, and bad input is an error that names the problem.
func TestValidFlagsMatchScanBehaviour(t *testing.T) {
	for directory, valid := range validFlags(t) {
		if got := scanners[directory].good(t); got != valid {
			t.Errorf("%s: valid=%v but behaviour says %v", directory, valid, got)
		}
	}
}

// checkSnippet type-checks source as a package with the given language version.
func checkSnippet(t *testing.T, version, source string) error {
	t.Helper()
	file, err := parser.ParseFile(fileSet, "snippet.go", source, 0)
	if err != nil {
		return err
	}
	_, err = (&types.Config{GoVersion: version}).Check("p", fileSet, []*ast.File{file}, nil)
	return err
}

// Go 1.27 allows methods with type parameters, with two documented limits (go.dev/doc/go1.27).
func TestGenericMethodLimits(t *testing.T) {
	method := "package p\ntype Rows struct{}\nfunc (Rows) ScanStruct[T any]() (T, error) { var zero T; return zero, nil }\n"
	if err := checkSnippet(t, "go1.27", method); err != nil {
		t.Fatalf("go1.27 accepts a generic method: %v", err)
	}
	if err := checkSnippet(t, "go1.26", method); err == nil {
		t.Fatal("a module with go 1.26 must not compile a generic method")
	}
	if err := checkSnippet(t, "go1.27", "package p\ntype Scanner interface{ ScanStruct[T any]() (T, error) }\n"); err == nil {
		t.Fatal("interface methods cannot have type parameters")
	}
	implements := method + "type User struct{}\ntype Scanner interface{ ScanStruct() (User, error) }\nvar _ Scanner = Rows{}\n"
	if err := checkSnippet(t, "go1.27", implements); err == nil {
		t.Fatal("a generic method does not implement an interface method")
	}
}
