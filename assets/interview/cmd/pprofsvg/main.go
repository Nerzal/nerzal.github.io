// Command pprofsvg renders a profile as a plain Graphviz SVG for an exercise page.
//
// pprof -svg wraps the graph for its pan/zoom script and has no fixed size, so this
// runs pprof -dot, drops legend lines that leak the local machine (Build ID paths),
// and lets Graphviz dot draw the SVG. Needs dot on PATH.
//
//	go run ../../cmd/pprofsvg -out cpu.svg -- -nodecount=40 -focus=FormatUserReport cpu.pprof
package main

import (
	"bytes"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"regexp"
)

// buildIDLine matches the "Build ID: <path><timestamp>" entry of pprof's legend, which ends at the next \l.
var buildIDLine = regexp.MustCompile(`Build ID: [^"]*?\\l`)

func main() {
	output := flag.String("out", "", "SVG file to write")
	flag.Parse()
	if *output == "" || flag.NArg() == 0 {
		fmt.Fprintln(os.Stderr, "usage: pprofsvg -out file.svg -- [pprof flags] profile")
		os.Exit(2)
	}
	if err := run(*output, flag.Args()); err != nil {
		fmt.Fprintln(os.Stderr, "pprofsvg:", err)
		os.Exit(1)
	}
}

func run(output string, pprofArguments []string) error {
	graph, err := exec.Command("go", append([]string{"tool", "pprof", "-dot"}, pprofArguments...)...).Output()
	if err != nil {
		return fmt.Errorf("go tool pprof -dot: %w", err)
	}
	render := exec.Command("dot", "-Tsvg", "-o", output)
	render.Stdin = bytes.NewReader(withoutLocalPaths(graph))
	render.Stderr = os.Stderr
	if err := render.Run(); err != nil {
		return fmt.Errorf("dot: %w", err)
	}
	return nil
}

func withoutLocalPaths(graph []byte) []byte {
	return buildIDLine.ReplaceAll(graph, nil)
}
