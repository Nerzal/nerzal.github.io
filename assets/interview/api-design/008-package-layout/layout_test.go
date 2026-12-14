package packagelayout_test

import (
	"encoding/json"
	"go/importer"
	"go/token"
	"go/types"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

const modulePath = "nerzal.github.io/interview/api-design/008-package-layout/"

var (
	fileSet = token.NewFileSet()
	loader  = importer.ForCompiler(fileSet, "source", nil)
	banned  = []string{"util", "common", "misc", "api", "types", "interfaces"}
)

// audit returns the layout rules that the exported API of directory breaks.
func audit(t *testing.T, directory string) []string {
	t.Helper()
	root, err := loader.Import(modulePath + directory)
	if err != nil {
		t.Fatal(err)
	}
	var violations []string
	add := func(rule string) {
		if !slices.Contains(violations, rule) {
			violations = append(violations, rule)
		}
	}
	prefix := strings.ToLower(root.Name())
	for _, name := range root.Scope().Names() {
		object := root.Scope().Lookup(name)
		if !object.Exported() {
			continue
		}
		if lower := strings.ToLower(name); strings.HasPrefix(lower, prefix) && lower != prefix {
			add("stutter")
		}
		if mentionsInternal(object.Type(), map[types.Type]bool{}) {
			add("internalLeak")
		}
		if named, ok := object.Type().(*types.Named); ok && name == "Client" {
			if structure, ok := named.Underlying().(*types.Struct); ok {
				for field := range structure.Fields() {
					if field.Exported() {
						add("exportedField")
					}
				}
			}
		}
	}
	for _, imported := range root.Imports() {
		if strings.HasPrefix(imported.Path(), modulePath+directory) && slices.Contains(banned, imported.Name()) {
			add("bannedPackage")
		}
	}
	return violations
}

// mentionsInternal reports whether an exported API element exposes a type from an internal package.
func mentionsInternal(t types.Type, seen map[types.Type]bool) bool {
	if seen[t] {
		return false
	}
	seen[t] = true
	switch current := t.(type) {
	case *types.Named:
		if current.Obj().Pkg() != nil && strings.Contains(current.Obj().Pkg().Path(), "/internal/") {
			return true
		}
		for method := range current.Methods() {
			if method.Exported() && mentionsInternal(method.Type(), seen) {
				return true
			}
		}
		return mentionsInternal(current.Underlying(), seen)
	case *types.Pointer:
		return mentionsInternal(current.Elem(), seen)
	case *types.Slice:
		return mentionsInternal(current.Elem(), seen)
	case *types.Map:
		return mentionsInternal(current.Key(), seen) || mentionsInternal(current.Elem(), seen)
	case *types.Signature:
		for variable := range current.Params().Variables() {
			if mentionsInternal(variable.Type(), seen) {
				return true
			}
		}
		for variable := range current.Results().Variables() {
			if mentionsInternal(variable.Type(), seen) {
				return true
			}
		}
	case *types.Struct:
		for field := range current.Fields() {
			if field.Exported() && mentionsInternal(field.Type(), seen) {
				return true
			}
		}
	}
	return false
}

func TestAuditFindsTheProblems(t *testing.T) {
	want := map[string][]string{
		"problem":          {"stutter", "exportedField"},
		"solution_clean":   nil,
		"solution_util":    {"bannedPackage"},
		"solution_exposed": {"exportedField", "internalLeak"},
	}
	for directory, expected := range want {
		got := audit(t, directory)
		slices.Sort(got)
		slices.Sort(expected)
		if !slices.Equal(got, expected) {
			t.Errorf("%s: violations = %v, want %v", directory, got, expected)
		}
	}
}

func TestValidFlagsMatchAudit(t *testing.T) {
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
	for _, current := range content.Steps {
		for _, item := range current.Choices {
			directory := filepath.Dir(item.File)
			if clean := len(audit(t, directory)) == 0; clean != item.Valid {
				t.Errorf("%s: valid=%v but audit clean=%v", directory, item.Valid, clean)
			}
		}
	}
}

// The go command, not convention, stops outsiders from importing an internal package.
func TestInternalPackageCannotBeImportedFromOutside(t *testing.T) {
	directory, err := os.MkdirTemp(".", "outsider-")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(directory)
	source := "package outsider\n\nimport _ \"" + modulePath + "solution_clean/internal/pool\"\n"
	if err := os.WriteFile(filepath.Join(directory, "outsider.go"), []byte(source), 0o644); err != nil {
		t.Fatal(err)
	}
	output, err := exec.Command("go", "build", "./"+filepath.Base(directory)).CombinedOutput()
	if err == nil || !strings.Contains(string(output), "use of internal package") {
		t.Fatalf("want 'use of internal package ... not allowed', got err=%v output=%s", err, output)
	}
}
