package typesafebuilder_test

import (
	"go/ast"
	"go/parser"
	"go/types"
	"strings"
	"testing"

	problem "nerzal.github.io/interview/api-design/028-type-safe-builder/problem"
	constant "nerzal.github.io/interview/api-design/028-type-safe-builder/solution_const"
	fluent "nerzal.github.io/interview/api-design/028-type-safe-builder/solution_fluent"
	typed "nerzal.github.io/interview/api-design/028-type-safe-builder/solution_typed"
)

const attack = "x' OR '1'='1"

// attempt describes one variant: where a hostile value ends up, and whether hostile text compiles as SQL.
type attempt struct {
	sqlWithHostileValue string
	control             string // compiles with constants only
	hostileFragment     string // a string variable used where SQL text or an identifier goes
}

var attempts = map[string]func() attempt{
	"solution_const": func() attempt {
		sql, _, _ := constant.Stmt("SELECT * FROM users WHERE name = ?", attack).Build()
		return attempt{sql,
			`package consumer
import q "example.com/query"
func Use() { q.Stmt("SELECT 1") }`,
			`package consumer
import q "example.com/query"
func Use(s string) { q.Stmt(s) }`}
	},
	"solution_typed": func() attempt {
		name := typed.NewColumn[string]("name")
		sql, _ := typed.From("users").Where(name.Eq(attack)).Build()
		return attempt{sql,
			`package consumer
import q "example.com/query"
func Use() { q.From("users").Where(q.NewColumn[string]("name").Eq("a")) }`,
			`package consumer
import q "example.com/query"
func Use(s string) { q.NewColumn[string](s) }`}
	},
	"solution_fluent": func() attempt {
		sql, _ := fluent.From("users").Where("name", "=", attack).Build()
		return attempt{sql,
			`package consumer
import q "example.com/query"
func Use() { q.From("users").Where("age", ">", 1) }`,
			`package consumer
import q "example.com/query"
func Use(s string) { q.From("users").Where(s, ">", 1) }`}
	},
}

// Valid means: a hostile value never reaches the SQL text, and hostile text cannot be passed as a fragment at all.
func TestValidFlagsMatchInjectionResistance(t *testing.T) {
	for directory, valid := range validFlags(t) {
		a := attempts[directory]()
		valueSafe := !strings.Contains(a.sqlWithHostileValue, attack)
		controlOK := compiles(t, directory, "example.com/query", a.control)
		fragmentRejected := !compiles(t, directory, "example.com/query", a.hostileFragment)
		if !controlOK {
			t.Fatalf("%s: the control consumer must compile, so a rejection means something", directory)
		}
		if got := valueSafe && fragmentRejected; got != valid {
			t.Errorf("%s: valid=%v but valueSafe=%v fragmentRejected=%v", directory, valid, valueSafe, fragmentRejected)
		}
	}
}

func TestProblemInjects(t *testing.T) {
	sql := problem.From("users").Where("name = '" + attack + "'").SQL()
	if !strings.Contains(sql, "OR '1'='1") {
		t.Fatalf("string concatenation puts the attack into the SQL: %s", sql)
	}
}

func TestPlaceholderCountIsChecked(t *testing.T) {
	if _, _, err := constant.Stmt("SELECT ? , ?", 1).Build(); err == nil {
		t.Fatal("two placeholders and one argument must be an error")
	}
}

// The typed column rejects a value of the wrong type at compile time.
func TestTypedColumnRejectsWrongValueType(t *testing.T) {
	consumer := `package consumer
import q "example.com/query"
func Use() { q.NewColumn[int]("age").Eq("ten") }`
	if compiles(t, "solution_typed", "example.com/query", consumer) {
		t.Fatal("a string value for an int column must not compile")
	}
}

// A method of a generic type cannot require more of T than the type does, so Gt stays a function.
// Go 1.27 generic methods add parameters of their own, they do not narrow the receiver's T either.
func TestMethodCannotNarrowTheReceiverConstraint(t *testing.T) {
	file, err := parser.ParseFile(fileSet, "method.go", "package p\ntype Column[T any] struct{}\nfunc (Column[T]) Gt(a, b T) bool { return a > b }", 0)
	if err != nil {
		t.Fatal(err)
	}
	_, err = (&types.Config{}).Check("p", fileSet, []*ast.File{file}, nil)
	if err == nil || !strings.Contains(err.Error(), "cannot use operator") {
		t.Fatalf("the type checker must reject > on an unconstrained T, got %v", err)
	}
	t.Log(err)
}
