//go:build !js

package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"testing"
)

// Usage: gorunner <practice.go> <practice_test.go>, run with the exercise's practice folder as working
// directory so the tests find ../cases.json. Prints go test -v output and the result; exits 1 unless PASS.
// gorunner -completions <file.json> writes the package members the editor suggests (CI, next to runner.wasm).
func main() {
	if len(os.Args) == 3 && os.Args[1] == "-completions" {
		content, err := json.Marshal(completions())
		if err == nil {
			err = os.WriteFile(os.Args[2], content, 0o644)
		}
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		return
	}
	testing.Init()
	_ = flag.CommandLine.Parse([]string{"-test.v=true"})
	if len(os.Args) != 3 {
		fmt.Fprintln(os.Stderr, "usage: gorunner <practice.go> <practice_test.go>")
		os.Exit(2)
	}
	files := map[string]string{}
	for index, name := range []string{"practice/practice.go", "practice/practice_test.go"} {
		content, err := os.ReadFile(os.Args[index+1])
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(2)
		}
		files[name] = string(content)
	}
	result := runTests(files)
	fmt.Println("RESULT", result)
	if result != "PASS" {
		os.Exit(1)
	}
}
