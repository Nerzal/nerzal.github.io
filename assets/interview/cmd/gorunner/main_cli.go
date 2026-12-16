//go:build !js

package main

import (
	"flag"
	"fmt"
	"os"
	"testing"
)

// Usage: gorunner <practice.go> <practice_test.go>, run with the exercise's practice folder as working
// directory so the tests find ../cases.json. Prints go test -v output and the result; exits 1 unless PASS.
func main() {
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
