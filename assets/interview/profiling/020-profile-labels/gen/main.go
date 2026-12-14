// Command gen runs the documented commands of this exercise and stores their text output next to exercise.json.
// Run it with `go generate` in the exercise folder. Absolute paths are cut so the committed files do not depend on the checkout location.
package main

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
)

type step struct {
	args   []string
	env    []string
	output string // empty: the command writes its own files
	stderr bool   // capture stderr instead of stdout
	append bool   // append to output instead of replacing it
	keep   string // when set, only lines matching this regular expression are written
}

var steps = []step{
	{args: []string{"go", "test", "-run=^TestWorkload$", "-count=1", "-cpuprofile=cpu.pprof", "."}},
	{args: []string{"go", "tool", "pprof", "-top", "-nodecount=4", "cpu.pprof"}, output: "top.txt"},
	{args: []string{"go", "tool", "pprof", "-tags", "cpu.pprof"}, output: "tags.txt"},
	{args: []string{"go", "tool", "pprof", "-top", "-nodecount=3", "-tagfocus=tenant=acme", "cpu.pprof"}, output: "tagfocus-acme.txt"},
	{args: []string{"go", "tool", "pprof", "-top", "-nodecount=3", "-tagfocus=tenant=globex", "cpu.pprof"}, output: "tagfocus-globex.txt"},
	{args: []string{"go", "tool", "pprof", "-top", "-nodecount=3", "-tagfocus=query=report", "cpu.pprof"}, output: "tagfocus-report.txt"},
	{args: []string{"go", "tool", "pprof", "-top", "-nodecount=3", "-tagignore=tenant=.*", "cpu.pprof"}, output: "tagignore-tenant.txt"},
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
			if err := write(current, filterLines(dropVolatile(clean(captured.String(), folder)), current.keep)); err != nil {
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

func filterLines(text, keep string) string {
	if keep == "" {
		return text
	}
	pattern := regexp.MustCompile(keep)
	var kept []string
	for _, line := range strings.Split(text, "\n") {
		if pattern.MatchString(line) {
			kept = append(kept, line)
		}
	}
	return strings.Join(kept, "\n") + "\n"
}

func write(current step, text string) error {
	flags := os.O_CREATE | os.O_WRONLY | os.O_TRUNC
	if current.append {
		flags = os.O_CREATE | os.O_WRONLY | os.O_APPEND
	}
	file, err := os.OpenFile(current.output, flags, 0o644)
	if err != nil {
		return err
	}
	if _, err := file.WriteString(text); err != nil {
		file.Close()
		return err
	}
	return file.Close()
}
