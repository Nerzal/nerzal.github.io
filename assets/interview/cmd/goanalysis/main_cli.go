//go:build !js

package main

import (
	"bufio"
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"slices"
	"strings"

	"golang.org/x/tools/go/gcexportdata"

	"nerzal.github.io/interview/cmd/gorunner/symbols"
)

// Usage: goanalysis -bundle <file> writes the js/wasm export data of every package the runner offers.
func main() {
	if len(os.Args) != 3 || os.Args[1] != "-bundle" {
		fmt.Fprintln(os.Stderr, "usage: goanalysis -bundle <file>")
		os.Exit(2)
	}
	packages, order, err := exportData()
	if err == nil {
		err = os.WriteFile(os.Args[2], encodeBundle(packages, order), 0o644)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

// runnerPackages are the import paths the runner's extracted symbols cover.
func runnerPackages() []string {
	var paths []string
	for key := range symbols.Symbols {
		paths = append(paths, key[:strings.LastIndex(key, "/")])
	}
	slices.Sort(paths)
	return slices.Compact(paths)
}

// exportData builds the runner packages for js/wasm and keeps only their export data, which carries
// every type the package's API refers to, so dependencies need no entry of their own.
func exportData() (map[string][]byte, []string, error) {
	command := exec.Command("go", append([]string{"list", "-export", "-f", "{{.ImportPath}} {{.Export}}"}, runnerPackages()...)...)
	command.Env = append(os.Environ(), "GOOS=js", "GOARCH=wasm")
	output, err := command.Output()
	if err != nil {
		return nil, nil, fmt.Errorf("go list -export: %w", err)
	}
	packages := map[string][]byte{}
	var order []string
	for line := range strings.Lines(strings.TrimSpace(string(output))) {
		path, exportFile, found := strings.Cut(strings.TrimSpace(line), " ")
		if !found {
			return nil, nil, fmt.Errorf("no export data for %s", path)
		}
		data, err := readExportData(exportFile)
		if err != nil {
			return nil, nil, fmt.Errorf("%s: %w", path, err)
		}
		packages[path] = data
		order = append(order, path)
	}
	return packages, order, nil
}

func readExportData(objectFile string) ([]byte, error) {
	file, err := os.Open(objectFile)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	// shortcut: NewReader is deprecated for Go 1.28+, where go list -export files are read with Read
	// directly; this module is on Go 1.27, whose export files are still archives.
	reader, err := gcexportdata.NewReader(bufio.NewReader(file)) //nolint:staticcheck
	if err != nil {
		return nil, err
	}
	var data bytes.Buffer
	_, err = data.ReadFrom(reader)
	return data.Bytes(), err
}
