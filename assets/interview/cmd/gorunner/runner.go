// Command gorunner runs an algorithm exercise's practice tests with the Yaegi Go interpreter.
// Built for js/wasm it backs the live-coding editor on the exercise pages (main_js.go); built for the
// host it is a small CLI that the content gate uses to check the runner against every exercise (main_cli.go).
//
// Browser build (CI does the same before hugo):
//
//	GOOS=js GOARCH=wasm go build -ldflags="-s -w" -o ../../static/interview/go/runner.wasm ./cmd/gorunner
package main

import (
	_ "embed"
	"errors"
	"fmt"
	"io"
	"reflect"
	"regexp"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/traefik/yaegi/interp"

	"nerzal.github.io/interview/cmd/gorunner/symbols"
)

// practiceImportPath is where the learner's files live inside the interpreter's virtual GOPATH.
const practiceImportPath = "exercise/practice"

//go:embed generic/cmp.go.txt
var cmpSource string

//go:embed generic/slices.go.txt
var slicesSource string

//go:embed generic/maps.go.txt
var mapsSource string

//go:embed generic/builtins.go.txt
var builtinsSource string

var ownsMinMax = regexp.MustCompile(`(?m)^func\s+(min|max)\s*[\[(]`)

// runnerSymbols is the standard library subset without Yaegi's own generic package sources: those cannot
// infer type parameters from ~[]E, so cmp, slices and maps come from the simpler sources in generic/.
// The "fmt/./fmt" key keeps fmt but skips the hook in Interpreter.Use that loads Yaegi's generic sources.
func runnerSymbols() interp.Exports {
	exports := interp.Exports{}
	for key, value := range symbols.Symbols {
		if key == "fmt/fmt" {
			exports["fmt/./fmt"] = value
			continue
		}
		exports[key] = value
	}
	return exports
}

// practiceFiles places the learner's files into the virtual GOPATH. Yaegi has no min and max builtins,
// so generic stand-ins are added unless the code defines its own.
func practiceFiles(files map[string]string) fstest.MapFS {
	filesystem := fstest.MapFS{}
	var userCode strings.Builder
	for name, content := range files {
		userCode.WriteString(content)
		filesystem["src/exercise/"+name] = &fstest.MapFile{Data: []byte(content)}
	}
	if !ownsMinMax.MatchString(userCode.String()) {
		filesystem["src/exercise/practice/zz_builtins.go"] = &fstest.MapFile{Data: []byte(builtinsSource)}
	}
	return filesystem
}

// compileTests interprets the practice package with its tests and returns the Test functions.
func compileTests(files map[string]string) ([]testing.InternalTest, error) {
	interpreter := interp.New(interp.Options{
		GoPath:               ".",
		SourcecodeFilesystem: practiceFiles(files),
		BuildTags:            []string{"practice"},
	})
	if err := interpreter.Use(runnerSymbols()); err != nil {
		return nil, err
	}
	for _, source := range []string{cmpSource, slicesSource, mapsSource} {
		if _, err := interpreter.Compile(source); err != nil {
			return nil, fmt.Errorf("generic stdlib: %w", err)
		}
	}
	if err := interpreter.EvalTest(practiceImportPath); err != nil {
		return nil, err
	}
	var tests []testing.InternalTest
	for name, value := range interpreter.Symbols(practiceImportPath)[practiceImportPath] {
		run, ok := reflect.TypeAssert[func(*testing.T)](value)
		if strings.HasPrefix(name, "Test") && ok {
			tests = append(tests, testing.InternalTest{Name: name, F: run})
		}
	}
	if len(tests) == 0 {
		return nil, errors.New("no Test functions found")
	}
	return tests, nil
}

// runTests compiles and runs the practice tests; go test -v output goes to stdout.
// The result is "PASS", "FAIL" or "COMPILE: <error>".
func runTests(files map[string]string) string {
	tests, err := compileTests(files)
	if err != nil {
		return "COMPILE: " + err.Error()
	}
	if testing.MainStart(browserDeps{}, tests, nil, nil, nil).Run() == 0 {
		return "PASS"
	}
	return "FAIL"
}

// corpusEntry mirrors the alias in package testing so testDeps can be satisfied without go test.
type corpusEntry = struct {
	Parent     string
	Path       string
	Data       []byte
	Values     []any
	Generation int
	IsSeed     bool
}

var errUnsupported = errors.New("not supported by the runner")

// browserDeps is the minimum testing.MainStart needs: test name matching, no profiles, no fuzzing.
type browserDeps struct{}

func (browserDeps) ImportPath() string { return practiceImportPath }
func (browserDeps) ModulePath() string { return "" }
func (browserDeps) MatchString(pattern, name string) (bool, error) {
	return regexp.MatchString(pattern, name)
}
func (browserDeps) SetPanicOnExit0(bool)                        {}
func (browserDeps) StartCPUProfile(io.Writer) error             { return errUnsupported }
func (browserDeps) StopCPUProfile()                             {}
func (browserDeps) StartTestLog(io.Writer)                      {}
func (browserDeps) StopTestLog() error                          { return nil }
func (browserDeps) WriteProfileTo(string, io.Writer, int) error { return errUnsupported }
func (browserDeps) CoordinateFuzzing(time.Duration, int64, time.Duration, int64, int, []corpusEntry, []reflect.Type, string, string) error {
	return errUnsupported
}
func (browserDeps) RunFuzzWorker(func(corpusEntry) error) error { return errUnsupported }
func (browserDeps) ReadCorpus(string, []reflect.Type) ([]corpusEntry, error) {
	return nil, nil
}
func (browserDeps) CheckCorpus([]any, []reflect.Type) error { return nil }
func (browserDeps) ResetCoverage()                          {}
func (browserDeps) SnapshotCoverage()                       {}
func (browserDeps) InitRuntimeCoverage() (string, func(string, string) (string, error), func() float64) {
	return "", nil, nil
}
