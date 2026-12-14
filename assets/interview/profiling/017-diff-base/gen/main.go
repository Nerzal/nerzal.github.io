// Command gen runs the documented commands of this exercise and stores their text output next to exercise.json.
// Run it with `go generate` in the exercise folder. Absolute paths are cut so the committed files do not depend on the checkout location.
package main

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

type step struct {
	args   []string
	env    []string
	output string // empty: the command writes its own files
	stderr bool   // capture stderr instead of stdout
}

var steps = []step{
	{args: []string{"go", "test", "-run=^TestWorkload$", "-count=1", "-memprofilerate=1", "-memprofile=before.pprof", "."}},
	{args: []string{"go", "test", "-tags=fixed", "-run=^TestWorkload$", "-count=1", "-memprofilerate=1", "-memprofile=after.pprof", "."}},
	{args: []string{"go", "tool", "pprof", "-sample_index=alloc_space", "-top", "-focus=problem", "-nodecount=6", "-nodefraction=0", "before.pprof"}, output: "before-space.txt"},
	{args: []string{"go", "tool", "pprof", "-sample_index=alloc_space", "-top", "-focus=problem", "-nodecount=6", "-nodefraction=0", "-diff_base=before.pprof", "after.pprof"}, output: "diff-space.txt"},
	{args: []string{"go", "tool", "pprof", "-sample_index=alloc_space", "-top", "-focus=problem", "-nodecount=3", "-nodefraction=0", "-base=before.pprof", "after.pprof"}, output: "base-space.txt"},
	{args: []string{"go", "tool", "pprof", "-sample_index=alloc_objects", "-top", "-focus=problem", "-nodecount=6", "-nodefraction=0", "-diff_base=before.pprof", "after.pprof"}, output: "diff-objects.txt"},
}

func main() {
	folder, err := os.Getwd()
	if err != nil {
		fail(err)
	}
	for _, current := range steps {
		fmt.Println("$", strings.Join(current.args, " "))
		command := exec.Command(current.args[0], current.args[1:]...)
		command.Env = append(os.Environ(), current.env...)
		var captured, other bytes.Buffer
		if current.stderr {
			command.Stderr, command.Stdout = &captured, &other
		} else {
			command.Stdout, command.Stderr = &captured, &other
		}
		if err := command.Run(); err != nil {
			fail(fmt.Errorf("%v: %w\n%s", current.args, err, other.String()))
		}
		if current.output != "" {
			if err := os.WriteFile(current.output, []byte(dropVolatile(clean(captured.String(), folder))), 0o644); err != nil {
				fail(err)
			}
		}
	}
	leftovers, _ := filepath.Glob("*.test*")
	for _, name := range leftovers {
		os.Remove(name)
	}
}

func clean(text, folder string) string {
	text = strings.ReplaceAll(text, "\r\n", "\n")
	for _, form := range []string{folder + string(filepath.Separator), filepath.ToSlash(folder) + "/"} {
		text = strings.ReplaceAll(text, form, "")
	}
	return strings.ReplaceAll(text, "\\", "/")
}

func fail(err error) {
	fmt.Fprintln(os.Stderr, err)
	os.Exit(1)
}

// dropVolatile removes pprof header lines that hold a timestamp or a temporary build path.
func dropVolatile(text string) string {
	var kept []string
	for _, line := range strings.Split(text, "\n") {
		if !strings.HasPrefix(line, "Build ID:") && !strings.HasPrefix(line, "Time:") {
			kept = append(kept, line)
		}
	}
	return strings.Join(kept, "\n")
}
