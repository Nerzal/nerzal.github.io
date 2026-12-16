//go:build js && wasm

package main

import (
	"flag"
	"syscall/js"
	"testing"
)

// goRunTests(files: Record<string, string>): string. Keys are paths below the exercise folder
// ("practice/practice.go", "practice/practice_test.go"); test output is written to stdout, which the
// worker captures through its globalThis.fs.
func goRunTests(_ js.Value, args []js.Value) any {
	files := map[string]string{}
	keys := js.Global().Get("Object").Call("keys", args[0])
	for index := 0; index < keys.Length(); index++ {
		name := keys.Index(index).String()
		files[name] = args[0].Get(name).String()
	}
	return runTests(files)
}

func main() {
	testing.Init()
	_ = flag.CommandLine.Parse([]string{"-test.v=true"})
	js.Global().Set("goRunTests", js.FuncOf(goRunTests))
	select {}
}
