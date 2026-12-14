package modulemajorversion_test

import (
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	problem "nerzal.github.io/interview/api-design/027-module-major-version/problem"
	shimV1 "nerzal.github.io/interview/api-design/027-module-major-version/solution_shim/v1"
	shimV2 "nerzal.github.io/interview/api-design/027-module-major-version/solution_shim/v2"
)

const repositoryPath = "nerzal.github.io/interview/api-design/027-module-major-version/"

// oldConsumer is code written against the 1.x API.
const oldConsumer = `package consumer
import db "example.com/db"
func Use() (db.Row, string, int) {
	c, err := db.Open("localhost", 5)
	if err != nil {
		return nil, "", 0
	}
	rows := c.Query("SELECT 1")
	var first db.Row
	if len(rows) > 0 {
		first = rows[0]
	}
	return first, db.Quote("x"), db.DefaultPort
}`

// bridgeConsumer hands a v1 value to code that is already on v2 during a gradual migration.
const bridgeConsumer = `package consumer
import (
	db "example.com/db"
	v2 "example.com/db/v2"
)
func Bridge(r db.Row) v2.Row { return r }`

// importerOf resolves paths to packages checked earlier and everything else from the standard library.
type importerOf map[string]*types.Package

func (i importerOf) Import(path string) (*types.Package, error) {
	if library, ok := i[path]; ok {
		return library, nil
	}
	return stdlib.Import(path)
}

func check(t *testing.T, directory, path string, known importerOf) (*types.Package, []string) {
	t.Helper()
	paths, _ := filepath.Glob(filepath.Join(directory, "*.go"))
	var files []*ast.File
	var sources []string
	for _, name := range paths {
		raw, err := os.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		sources = append(sources, string(raw))
		file, err := parser.ParseFile(fileSet, name, raw, parser.ParseComments)
		if err != nil {
			t.Fatal(err)
		}
		files = append(files, file)
	}
	library, err := (&types.Config{Importer: known}).Check(path, fileSet, files, nil)
	if err != nil {
		t.Fatalf("%s: %v", directory, err)
	}
	return library, sources
}

func consumerCompiles(t *testing.T, source string, known importerOf) bool {
	t.Helper()
	consumer, err := parser.ParseFile(token.NewFileSet(), "consumer.go", source, 0)
	if err != nil {
		t.Fatal(err)
	}
	failed := false
	config := types.Config{Importer: known, Error: func(error) { failed = true }}
	_, _ = config.Check("consumer", fileSet, []*ast.File{consumer}, nil)
	return !failed
}

// plan is what a maintainer ships: the 1.x module and, if any, the 2.x module.
type plan struct {
	oldCompiles    bool
	canBridge      bool
	forwardsFixes  bool // v1 source forwards to v2 and says how to migrate
	deprecatedMark bool
}

func (p plan) valid() bool {
	return p.oldCompiles && p.canBridge && p.forwardsFixes && p.deprecatedMark
}

func planFor(t *testing.T, directory string) plan {
	t.Helper()
	directory = strings.Split(filepath.ToSlash(directory), "/")[0]
	known := importerOf{}
	v1Dir, v1Path := directory, "example.com/db"
	if _, err := os.Stat(filepath.Join(directory, "v1")); err == nil {
		v2Library, _ := check(t, filepath.Join(directory, "v2"), "example.com/db/v2", known)
		known["example.com/db/v2"] = v2Library
		known[repositoryPath+directory+"/v2"] = v2Library
		v1Dir = filepath.Join(directory, "v1")
	}
	v1Library, sources := check(t, v1Dir, v1Path, known)
	known[v1Path] = v1Library
	joined := strings.Join(sources, "\n")
	return plan{
		oldCompiles:    consumerCompiles(t, oldConsumer, known),
		canBridge:      consumerCompiles(t, bridgeConsumer, known),
		forwardsFixes:  strings.Contains(joined, "//go:fix inline") && strings.Contains(joined, "/v2\"\n"),
		deprecatedMark: strings.Contains(joined, "Deprecated:"),
	}
}

func TestShimOpenKeepsTheSecondsAndExposesV2(t *testing.T) {
	c, err := shimV1.Open("localhost", 5)
	if err != nil || c.V2().Timeout() != 5*time.Second {
		t.Fatalf("a v1 timeout of 5 seconds must reach the v2 client, got %v %v", c, err)
	}
	var row shimV2.Row = shimV1.Row{"n": 1}
	if row["n"] != 1 || shimV1.Quote("a'b") != shimV2.Quote("a'b") {
		t.Fatal("aliases and forwarded helpers behave like v2")
	}
}

func TestProblemClientCannotGrowInPlace(t *testing.T) {
	c, _ := problem.Open("localhost", 1)
	if c.Query("SELECT 1") != nil || c.Timeout != time.Second {
		t.Fatal("the v1 API swallows errors and exposes fields that callers may already use")
	}
}

// Valid means: old code still compiles, v1 and v2 values connect, and v1 points at v2 for migration.
func TestValidFlagsMatchTheMigrationPlan(t *testing.T) {
	for directory, valid := range validFlags(t) {
		got := planFor(t, directory)
		if got.valid() != valid {
			t.Errorf("%s: valid=%v but plan is %+v", directory, valid, got)
		}
	}
}
