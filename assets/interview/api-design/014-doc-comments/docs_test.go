package doccomments_test

import (
	"encoding/json"
	"go/ast"
	"go/doc"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

var (
	fileSet = token.NewFileSet()
	stdlib  = importer.ForCompiler(fileSet, "source", nil)
)

type libraryImporter struct{ library *types.Package }

func (i libraryImporter) Import(path string) (*types.Package, error) {
	if path == "example.com/db" {
		return i.library, nil
	}
	return stdlib.Import(path)
}

func parseDirectory(t *testing.T, directory string) []*ast.File {
	t.Helper()
	paths, err := filepath.Glob(filepath.Join(directory, "*.go"))
	if err != nil || len(paths) == 0 {
		t.Fatalf("no Go files in %s: %v", directory, err)
	}
	var files []*ast.File
	for _, path := range paths {
		file, err := parser.ParseFile(fileSet, path, nil, parser.ParseComments)
		if err != nil {
			t.Fatal(err)
		}
		files = append(files, file)
	}
	return files
}

// libraryFiles keeps the non-test files, which is what go doc and pkg.go.dev show.
func libraryFiles(files []*ast.File) []*ast.File {
	var kept []*ast.File
	for _, file := range files {
		if !strings.HasSuffix(fileSet.File(file.Pos()).Name(), "_test.go") {
			kept = append(kept, file)
		}
	}
	return kept
}

// functions includes constructors, which go/doc files under their result type.
func functions(pkg *doc.Package) []*doc.Func {
	all := slices.Clone(pkg.Funcs)
	for _, typ := range pkg.Types {
		all = append(all, typ.Funcs...)
	}
	return all
}

// conventionProblems applies go.dev/doc/comment: a package comment starting with "Package ",
// doc comments starting with the declared name, and a "Deprecated:" paragraph.
func conventionProblems(t *testing.T, directory string) []string {
	t.Helper()
	pkg, err := doc.NewFromFiles(fileSet, libraryFiles(parseDirectory(t, directory)), "example.com/db")
	if err != nil {
		t.Fatal(err)
	}
	var problems []string
	if !strings.HasPrefix(pkg.Doc, "Package "+pkg.Name) {
		problems = append(problems, "package comment")
	}
	check := func(name, text string) {
		if !strings.HasPrefix(text, name+" ") && !strings.HasPrefix(text, "Deprecated:") {
			problems = append(problems, name)
		}
	}
	for _, value := range pkg.Vars {
		check(value.Names[0], value.Doc)
	}
	for _, typ := range pkg.Types {
		check(typ.Name, typ.Doc)
		for _, method := range typ.Methods {
			check(method.Name, method.Doc)
		}
	}
	for _, function := range functions(pkg) {
		check(function.Name, function.Doc)
	}
	deprecated := false
	for _, function := range functions(pkg) {
		deprecated = deprecated || strings.Contains("\n\n"+function.Doc, "\n\nDeprecated: ")
	}
	if !deprecated {
		problems = append(problems, "Deprecated paragraph")
	}
	return problems
}

// codeInDocs returns the indented code blocks of every doc comment, which readers copy and paste.
func codeInDocs(t *testing.T, directory string) string {
	t.Helper()
	pkg, _ := doc.NewFromFiles(fileSet, libraryFiles(parseDirectory(t, directory)), "example.com/db")
	texts := []string{pkg.Doc}
	for _, function := range functions(pkg) {
		texts = append(texts, function.Doc)
	}
	var code []string
	for _, text := range texts {
		for line := range strings.SplitSeq(text, "\n") {
			if strings.HasPrefix(line, "\t") {
				code = append(code, line)
			}
		}
	}
	return strings.Join(code, "\n")
}

func snippetCompiles(t *testing.T, directory, snippet string) bool {
	t.Helper()
	library, err := (&types.Config{Importer: stdlib}).Check("example.com/db", fileSet, libraryFiles(parseDirectory(t, directory)), nil)
	if err != nil {
		t.Fatal(err)
	}
	source := "package consumer\nimport (\n\t\"fmt\"\n\tdb \"example.com/db\"\n)\nvar _ = fmt.Sprint\nvar _ = db.Open\nfunc Use() error {\n" + snippet + "\n\treturn nil\n}"
	file, err := parser.ParseFile(fileSet, "snippet.go", source, 0)
	if err != nil {
		t.Fatal(err)
	}
	failed := false
	config := types.Config{Importer: libraryImporter{library}, Error: func(error) { failed = true }}
	_, _ = config.Check("consumer", fileSet, []*ast.File{file}, nil)
	return !failed
}

// executableExamples reports whether every Example has an // Output: comment, the only form go test runs.
func executableExamples(t *testing.T, directory string) bool {
	t.Helper()
	examples := doc.Examples(parseDirectory(t, directory)...)
	for _, example := range examples {
		if example.Output == "" && !example.EmptyOutput {
			return false
		}
	}
	return len(examples) > 0
}

func TestProblemBreaksTheConventions(t *testing.T) {
	problems := conventionProblems(t, "problem")
	for _, want := range []string{"package comment", "ErrNoAddr", "Conn", "Open", "Addr", "Deprecated paragraph"} {
		found := false
		for _, got := range problems {
			found = found || got == want
		}
		if !found {
			t.Errorf("expected problem %q in %v", want, problems)
		}
	}
}

// Valid means: conventions hold, any code shown in docs compiles, and every example is run by go test.
func TestValidFlagsMatchDocQuality(t *testing.T) {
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
	for _, step := range content.Steps {
		for _, item := range step.Choices {
			directory := filepath.Dir(item.File)
			snippet := codeInDocs(t, directory)
			good := len(conventionProblems(t, directory)) == 0 &&
				(snippet == "" || snippetCompiles(t, directory, snippet)) &&
				executableExamples(t, directory)
			if good != item.Valid {
				t.Errorf("%s: valid=%v but doc quality=%v", directory, item.Valid, good)
			}
		}
	}
}

func TestStaleSnippetDoesNotCompileAndOutputlessExampleNeverRuns(t *testing.T) {
	if snippetCompiles(t, "solution_snippet", codeInDocs(t, "solution_snippet")) {
		t.Fatal("the pasted snippet should no longer compile")
	}
	if executableExamples(t, "solution_nooutput") || !executableExamples(t, "solution_example") {
		t.Fatal("only the example with an Output comment is executable")
	}
}
