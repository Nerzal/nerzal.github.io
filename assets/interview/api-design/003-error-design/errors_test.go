package errordesign_test

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"nerzal.github.io/interview/api-design/003-error-design/driver"
	"nerzal.github.io/interview/api-design/003-error-design/problem"
	"nerzal.github.io/interview/api-design/003-error-design/solution_sentinel"
	"nerzal.github.io/interview/api-design/003-error-design/solution_typed"
	"nerzal.github.io/interview/api-design/003-error-design/solution_wrapdriver"
)

type api struct {
	get      func(key string) error
	set      func(key string) error
	del      func(key string) error
	notFound error
	timeout  error
}

func apis() map[string]api {
	sentinel := solution_sentinel.Open()
	typed := solution_typed.Open()
	wrapped := solution_wrapdriver.Open()
	return map[string]api{
		"solution_sentinel": {
			get:      func(key string) error { _, err := sentinel.Get(key); return err },
			set:      func(key string) error { return sentinel.Set(key, "v") },
			del:      sentinel.Delete,
			notFound: solution_sentinel.ErrNotFound, timeout: solution_sentinel.ErrTimeout,
		},
		"solution_typed": {
			get:      func(key string) error { _, err := typed.Get(key); return err },
			set:      func(key string) error { return typed.Set(key, "v") },
			del:      typed.Delete,
			notFound: solution_typed.ErrNotFound, timeout: solution_typed.ErrTimeout,
		},
		"solution_wrapdriver": {
			get:      func(key string) error { _, err := wrapped.Get(key); return err },
			set:      func(key string) error { return wrapped.Set(key, "v") },
			del:      wrapped.Delete,
			notFound: solution_wrapdriver.ErrNotFound, timeout: solution_wrapdriver.ErrTimeout,
		},
	}
}

func TestProblemLosesOrLeaksErrors(t *testing.T) {
	client := problem.Open()
	var driverError *driver.Error
	_, getErr := client.Get("missing")
	if !errors.As(getErr, &driverError) {
		t.Error("Get should leak *driver.Error")
	}
	if setErr := client.Set("slow", "v"); errors.As(setErr, &driverError) && driverError.Code == driver.CodeTimeout {
		t.Error("Set should have dropped the driver error from the chain")
	}
	if delErr := client.Delete("slow"); delErr == nil || delErr.Error() != "key not found" {
		t.Errorf("Delete reports a timeout as %v", delErr)
	}
}

// valid = callers can match with errors.Is AND the third-party driver type is not reachable.
func TestValidFlagsMatchErrorContract(t *testing.T) {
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
	for name, candidate := range apis() {
		var driverError *driver.Error
		matches := errors.Is(candidate.get("missing"), candidate.notFound) &&
			errors.Is(candidate.set("slow"), candidate.timeout) &&
			errors.Is(candidate.del("slow"), candidate.timeout) &&
			!errors.Is(candidate.set("slow"), candidate.notFound)
		leaks := errors.As(candidate.get("missing"), &driverError)
		if got := matches && !leaks; got != flags[name] {
			t.Errorf("%s: valid=%v but matches=%v leaks=%v", name, flags[name], matches, leaks)
		}
	}
}

func TestTypedErrorCarriesContext(t *testing.T) {
	_, err := solution_typed.Open().Get("missing")
	var opError *solution_typed.OpError
	if !errors.As(err, &opError) || opError.Op != "get" || opError.Key != "missing" || !errors.Is(err, solution_typed.ErrNotFound) {
		t.Fatalf("err = %#v", err)
	}
}
