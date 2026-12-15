package interfaces_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"unsafe"

	"nerzal.github.io/interview/go-internals/internal/goexec"
)

func TestPredictedOutput(t *testing.T) {
	if unsafe.Sizeof(uintptr(0)) != 8 {
		t.Skip("the 16 byte interface size is the 64-bit value")
	}
	result := goexec.Run(t, ".", "./predict", 0)
	want := "1 16\nrecovered: runtime error: comparing uncomparable type []int\n"
	if result.Stdout != want || result.ExitCode != 0 {
		t.Fatalf("stdout %q exit %d stderr %q", result.Stdout, result.ExitCode, result.Stderr)
	}
}

func compile(t *testing.T, body string) (string, error) {
	t.Helper()
	dir := t.TempDir()
	source := `package main

type counter struct{ n int }

func (c *counter) Inc() { c.n++ }

type incrementer interface{ Inc() }

func main() {
` + body + `
}
`
	if err := os.WriteFile(filepath.Join(dir, "main.go"), []byte(source), 0o644); err != nil {
		t.Fatal(err)
	}
	command := exec.Command("go", "build", "-o", filepath.Join(dir, "out"), "main.go")
	command.Dir = dir
	output, err := command.CombinedOutput()
	return string(output), err
}

func TestPointerReceiverIsNotInTheValueMethodSet(t *testing.T) {
	output, err := compile(t, "\tvar _ incrementer = counter{}")
	if err == nil || !strings.Contains(output, "method Inc has pointer receiver") {
		t.Fatalf("err %v output %q", err, output)
	}
	if output, err := compile(t, "\tvar _ incrementer = &counter{}"); err != nil {
		t.Fatalf("pointer should implement the interface: %v %s", err, output)
	}
}

func TestAddressableValueCallsPointerMethodButMapElementDoesNot(t *testing.T) {
	if output, err := compile(t, "\tvalue := counter{}\n\tvalue.Inc()"); err != nil {
		t.Fatalf("addressable variable: %v %s", err, output)
	}
	output, err := compile(t, "\tm := map[string]counter{}\n\tm[\"a\"].Inc()")
	if err == nil || !strings.Contains(output, "cannot call pointer method Inc") {
		t.Fatalf("err %v output %q", err, output)
	}
}
