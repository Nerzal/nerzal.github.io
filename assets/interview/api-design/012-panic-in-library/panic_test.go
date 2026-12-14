package panicinlibrary_test

import (
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	problem "nerzal.github.io/interview/api-design/012-panic-in-library/problem"
	documented "nerzal.github.io/interview/api-design/012-panic-in-library/solution_doc"
	db "nerzal.github.io/interview/api-design/012-panic-in-library/solution_error"
	recovering "nerzal.github.io/interview/api-design/012-panic-in-library/solution_recover"
)

var badInputs = []string{"localhost", "localhost:abc", ""}

func panics(run func()) (panicked bool) {
	defer func() { panicked = recover() != nil }()
	run()
	return false
}

// A library cannot recover from log.Fatal: the whole process exits with status 1.
func TestProblemLogFatalKillsTheProcess(t *testing.T) {
	if os.Getenv("EXERCISE_CRASH") == "1" {
		problem.ParseDSN("localhost:abc")
		return
	}
	command := exec.Command(os.Args[0], "-test.run=^TestProblemLogFatalKillsTheProcess$")
	command.Env = append(os.Environ(), "EXERCISE_CRASH=1")
	var exit *exec.ExitError
	if err := command.Run(); !errors.As(err, &exit) || exit.ExitCode() != 1 {
		t.Fatalf("expected exit status 1, got %v", err)
	}
	if !panics(func() { problem.ParseDSN("localhost") }) {
		t.Fatal("a missing port should panic")
	}
}

func TestErrorSolutionReportsBadInputWithoutPanic(t *testing.T) {
	for _, input := range badInputs {
		var err error
		if panics(func() { _, err = db.Parse(input) }) || !errors.Is(err, db.ErrInvalidDSN) {
			t.Errorf("Parse(%q): want a wrapped ErrInvalidDSN without panic, got %v", input, err)
		}
	}
	config, err := db.Parse("localhost:5432")
	if err != nil || config != (db.Config{Host: "localhost", Port: 5432}) {
		t.Fatalf("valid input broke: %v %v", config, err)
	}
	if _, err := db.Parse("h:x"); !errors.Is(err, db.ErrInvalidDSN) {
		t.Fatal("strconv error should be wrapped too")
	}
}

func TestMustVariantAndOldNameKeepOldBehaviour(t *testing.T) {
	if !panics(func() { db.MustParse("localhost") }) || !panics(func() { db.ParseDSN("localhost") }) {
		t.Fatal("Must variant and deprecated ParseDSN keep panicking")
	}
	if db.ParseDSN("h:1").Port != 1 {
		t.Fatal("old signature func(string) Config must keep working")
	}
}

// Swallowing the panic hides the failure: the caller gets a zero Config and cannot tell.
func TestRecoverSolutionHidesTheFailure(t *testing.T) {
	var parse func(string) recovering.Config = recovering.ParseDSN
	if parse("localhost") != (recovering.Config{}) || parse("") != (recovering.Config{}) {
		t.Fatal("bad input should yield the zero Config")
	}
	if recovering.ParseDSN("localhost:0") != (recovering.Config{Host: "localhost"}) {
		t.Fatal("port 0 is indistinguishable from failure by value alone")
	}
}

func TestValidFlagsMatchBehaviour(t *testing.T) {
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
	// Valid means: bad input is reported to the caller as an error, and the process keeps running.
	reportsError := map[string]bool{
		"solution_error": func() bool {
			_, err := db.Parse("localhost")
			return err != nil
		}(),
		"solution_recover": false, // signature has no error result, see test above
		"solution_doc":     false, // its only way to report bad input is a panic, checked below
	}
	for _, step := range content.Steps {
		for _, item := range step.Choices {
			directory := filepath.Dir(item.File)
			if reportsError[directory] != item.Valid {
				t.Errorf("%s: valid=%v but reports error=%v", directory, item.Valid, reportsError[directory])
			}
		}
	}
	if !panics(func() { documented.ParseDSN("") }) {
		t.Fatal("documented panic is still a panic for untrusted input")
	}
}
