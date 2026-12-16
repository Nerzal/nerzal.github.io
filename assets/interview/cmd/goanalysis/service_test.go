//go:build !js

package main

import (
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync"
	"testing"
)

var (
	sharedService     *Service
	sharedServiceErr  error
	sharedServiceOnce sync.Once
)

// newTestService builds the export data bundle the way CI does and loads it through the bundle format.
func newTestService(t *testing.T) *Service {
	t.Helper()
	if testing.Short() {
		t.Skip("builds the standard library for js/wasm")
	}
	sharedServiceOnce.Do(func() {
		packages, order, err := exportData()
		if err != nil {
			sharedServiceErr = err
			return
		}
		decoded, err := decodeBundle(encodeBundle(packages, order))
		if err != nil {
			sharedServiceErr = err
			return
		}
		sharedService, sharedServiceErr = NewService(decoded)
		if sharedServiceErr == nil {
			docs, err := stdlibDocs()
			sharedServiceErr = err
			sharedService.SetDocs(docs)
		}
	})
	if sharedServiceErr != nil {
		t.Fatal(sharedServiceErr)
	}
	return sharedService
}

var packageClause = regexp.MustCompile(`(?m)^package \w+`)

// TestEveryReferenceSolutionChecksClean: the service must know everything the runner runs; a false error
// on a correct solution would teach the learner something wrong.
func TestEveryReferenceSolutionChecksClean(t *testing.T) {
	service := newTestService(t)
	solutions, _ := filepath.Glob(filepath.Join("..", "..", "algorithms", "*", "solution.go"))
	if len(solutions) == 0 {
		t.Fatal("no solutions found")
	}
	for _, solution := range solutions {
		exercise := filepath.Dir(solution)
		source, err := os.ReadFile(solution)
		if err != nil {
			t.Fatal(err)
		}
		test, err := os.ReadFile(filepath.Join(exercise, "practice", "practice_test.go"))
		if err != nil {
			t.Fatal(err)
		}
		service.SetTest(string(test))
		if diagnostics := service.Diagnose(packageClause.ReplaceAllString(string(source), "package practice")); len(diagnostics) > 0 {
			t.Errorf("%s: %+v", filepath.Base(exercise), diagnostics)
		}
	}
	service.SetTest("")
}

// completeAt completes at the "|" marker and returns the labels.
func completeAt(t *testing.T, service *Service, source string) []string {
	t.Helper()
	cursor := strings.Index(source, "|")
	result := service.Complete(strings.Replace(source, "|", "", 1), cursor)
	var labels []string
	for _, option := range result.Options {
		labels = append(labels, option.Label)
	}
	return labels
}

const lruHeader = `package practice

import (
	"container/list"
	"strings"
)

type entry struct{ key, value int }

type base struct{ hits int }

func (b *base) Reset() { b.hits = 0 }

type Cache struct {
	base
	capacity int
	order    *list.List
	items    map[int]*list.Element
}

func (cache *Cache) Get(key int) (int, bool) {
`

func TestCompletionOnUnfinishedCode(t *testing.T) {
	service := newTestService(t)
	for _, test := range []struct {
		name    string
		source  string
		want    []string
		without []string
	}{
		{"dangling dot before the next statement", lruHeader + "\tcache.|\n\treturn 0, false\n}\n", []string{"capacity", "order", "items", "Get", "hits", "Reset"}, nil},
		{"partial word", lruHeader + "\tcache.it|\n\treturn 0, false\n}\n", []string{"items"}, nil},
		{"method on a stdlib type", lruHeader + "\tcache.order.|\n\treturn 0, false\n}\n", []string{"PushFront", "MoveToFront", "Len"}, []string{"root", "len"}},
		{"field of a map value", lruHeader + "\tif element, ok := cache.items[key]; ok {\n\t\telement.|\n\t}\n\treturn 0, false\n}\n", []string{"Value", "Next"}, nil},
		{"dot inside an expression", lruHeader + "\treturn cache.|, false\n}\n", []string{"capacity"}, nil},
		{"package member", lruHeader + "\t_ = strings.|\n\treturn 0, false\n}\n", []string{"Split", "Builder", "Fields"}, []string{"indexFunc"}},
		{"runner slices, not the real one", "package practice\n\nimport \"slices\"\n\nfunc F() {\n\tslices.|\n}\n", []string{"Sort", "SortFunc", "Contains"}, []string{"Collect", "All"}},
		{"package not imported yet", "package practice\n\nfunc F() {\n\tstrings.|\n}\n", []string{"Split"}, nil},
		{"names in scope", lruHeader + "\tvalue := 1\n\tva|\n\treturn 0, false\n}\n", []string{"value", "key", "cache", "list", "entry", "min", "len"}, nil},
		{"locals declared later are not in scope", lruHeader + "\tva|\n\tvalue := 1\n\t_ = value\n\treturn 0, false\n}\n", []string{"key"}, []string{"value"}},
	} {
		t.Run(test.name, func(t *testing.T) {
			labels := completeAt(t, service, test.source)
			for _, want := range test.want {
				if !slices.Contains(labels, want) {
					t.Errorf("missing %q in %v", want, labels)
				}
			}
			for _, unwanted := range test.without {
				if slices.Contains(labels, unwanted) {
					t.Errorf("unexpected %q", unwanted)
				}
			}
		})
	}
}

func TestCompletionReplacesFromTheWordStart(t *testing.T) {
	service := newTestService(t)
	// "ä" is 2 bytes but 1 UTF-16 unit: offsets must stay in the editor's units.
	source := "package practice\n\n// Größe\nfunc F(cache map[int]int) {\n\t_ = len(cac|\n}\n"
	cursor := strings.Index(source, "|")
	result := service.Complete(strings.Replace(source, "|", "", 1), len([]rune(source[:cursor])))
	if want := len([]rune(source[:cursor])) - len("cac"); result.From != want {
		t.Errorf("from = %d, want %d", result.From, want)
	}
}

func TestDiagnostics(t *testing.T) {
	service := newTestService(t)
	for _, test := range []struct {
		name, source, want string
	}{
		{"undefined name", "package practice\n\nfunc F() int {\n\treturn missing\n}\n", "undefined: missing"},
		{"syntax error", "package practice\n\nfunc F() int {\n\treturn (\n}\n", "expected"},
		{"package outside the runner", "package practice\n\nimport \"net/http\"\n\nvar _ = http.Get\n", "not available in the browser runner"},
		{"wrong type", "package practice\n\nfunc F() int {\n\treturn \"x\"\n}\n", "cannot use"},
	} {
		t.Run(test.name, func(t *testing.T) {
			diagnostics := service.Diagnose(test.source)
			if len(diagnostics) == 0 || !strings.Contains(diagnostics[0].Message, test.want) {
				t.Errorf("want a diagnostic containing %q, got %+v", test.want, diagnostics)
			}
		})
	}
}

func TestTestFileErrorsSurface(t *testing.T) {
	service := newTestService(t)
	service.SetTest("package practice\n\nimport \"testing\"\n\nfunc TestF(t *testing.T) {\n\t_ = F(1)\n}\n")
	defer service.SetTest("")
	diagnostics := service.Diagnose("package practice\n\nfunc F() int { return 0 }\n")
	if len(diagnostics) != 1 || !strings.Contains(diagnostics[0].Message, "practice_test.go:6") {
		t.Errorf("want the test file's error on line 1, got %+v", diagnostics)
	}
}

func TestHover(t *testing.T) {
	service := newTestService(t)
	source := lruHeader + "\tcache.order.PushFront(key)\n\treturn 0, false\n}\n"
	hover := service.Hover(source, strings.Index(source, "PushFront")+2)
	if hover == nil || !strings.Contains(hover.Text, "func (*list.List).PushFront(v any) *list.Element") {
		t.Errorf("hover = %+v", hover)
	}
}

func TestTestFileNamesStayOutOfCompletion(t *testing.T) {
	service := newTestService(t)
	service.SetTest("package practice\n\nimport \"testing\"\n\nfunc TestCache(t *testing.T) {}\n\nfunc helperFromTest() {}\n")
	defer service.SetTest("")
	labels := completeAt(t, service, "package practice\n\nfunc F() {\n\the|\n}\n")
	if slices.Contains(labels, "TestCache") || slices.Contains(labels, "helperFromTest") {
		t.Errorf("test file names offered: %v", labels)
	}
	if !slices.Contains(labels, "F") {
		t.Errorf("own function missing: %v", labels)
	}
}

// applyCompletion applies option and its import edit the way the editor does, from the "|" marker.
func applyCompletion(t *testing.T, service *Service, source, label string) string {
	t.Helper()
	cursor := strings.Index(source, "|")
	plain := strings.Replace(source, "|", "", 1)
	result := service.Complete(plain, cursor)
	for _, option := range result.Options {
		if option.Label != label {
			continue
		}
		units := []rune(plain) // ASCII test sources: runes and UTF-16 units coincide
		text := string(units[:result.From]) + label + string(units[cursor:])
		if option.Edit != nil {
			text = string(units[:option.Edit.From]) + option.Edit.Insert + string(units[option.Edit.To:result.From]) + label + string(units[cursor:])
		}
		return text
	}
	t.Fatalf("%q not offered", label)
	return ""
}

func TestAutoImport(t *testing.T) {
	service := newTestService(t)
	for _, test := range []struct{ name, source, label string }{
		{"no imports yet", "//go:build practice\n\n// Package practice.\npackage practice\n\nfunc F() []string {\n\treturn strings.|\n}\n", "Fields"},
		{"single import", "package practice\n\nimport \"sort\"\n\nvar _ = sort.Ints\n\nfunc F() []string {\n\treturn strings.|\n}\n", "Fields"},
		{"import block", "package practice\n\nimport (\n\t\"sort\"\n)\n\nvar _ = sort.Ints\n\nfunc F() []string {\n\treturn strings.|\n}\n", "Fields"},
		{"nested path", "package practice\n\nfunc F() {\n\tvar items []int\n\theap.|\n}\n", "Init"},
		{"package name", "package practice\n\nfunc F() []string {\n\treturn stri|\n}\n", "strings"},
	} {
		t.Run(test.name, func(t *testing.T) {
			text := applyCompletion(t, service, test.source, test.label)
			if test.label == "Fields" {
				text = strings.Replace(text, "strings.Fields", "strings.Fields(\"a b\")", 1)
			}
			if test.label == "strings" {
				text = strings.Replace(text, "return strings", "return strings.Fields(\"a\")", 1)
			}
			if test.label == "Init" {
				text = strings.Replace(text, "heap.Init", "_ = heap.Init\n\t_ = items", 1)
			}
			if diagnostics := service.Diagnose(text); len(diagnostics) > 0 {
				t.Errorf("after the import:\n%s\n%+v", text, diagnostics)
			}
			if formatted := service.Format(text); formatted == nil || *formatted != text {
				t.Errorf("gofmt changes the result:\n%s", text)
			}
		})
	}
}

func TestImportedUnderAliasNeedsNoEdit(t *testing.T) {
	service := newTestService(t)
	source := "package practice\n\nimport str \"strings\"\n\nfunc F() []string {\n\treturn str.|\n}\n"
	cursor := strings.Index(source, "|")
	for _, option := range service.Complete(strings.Replace(source, "|", "", 1), cursor).Options {
		if option.Edit != nil {
			t.Fatalf("%s carries an import edit", option.Label)
		}
	}
}

func TestFormat(t *testing.T) {
	service := newTestService(t)
	if formatted := service.Format("package practice\nfunc F( ) int {return 1}\n"); formatted == nil || *formatted != "package practice\n\nfunc F() int { return 1 }\n" {
		t.Errorf("format = %v", formatted)
	}
	if service.Format("package practice\nfunc F( {\n") != nil {
		t.Error("broken code must not be formatted")
	}
}

func TestSignatureHelp(t *testing.T) {
	service := newTestService(t)
	for _, test := range []struct {
		name, source, label, activeParam string
	}{
		{"just opened", "package practice\n\nimport \"strings\"\n\nfunc F() {\n\t_ = strings.Split(|\n}\n", "Split(s string, sep string) []string", "s string"},
		{"second argument, unfinished", "package practice\n\nimport \"strings\"\n\nfunc F() {\n\t_ = strings.Split(\"a\", |\n}\n", "Split(s string, sep string) []string", "sep string"},
		{"comma inside a string", "package practice\n\nimport \"strings\"\n\nfunc F() {\n\t_ = strings.Split(\"a,b\"|)\n}\n", "Split(s string, sep string) []string", "s string"},
		{"nested call", "package practice\n\nimport \"strings\"\n\nfunc F() {\n\t_ = strings.Repeat(strings.ToUpper(|), 2)\n}\n", "ToUpper(s string) string", "s string"},
		{"variadic", "package practice\n\nimport \"fmt\"\n\nfunc F() {\n\tfmt.Println(1, 2, |\n}\n", "Println(a ...any) (n int, err error)", "a ...any"},
		{"method", "package practice\n\nimport \"container/list\"\n\nfunc F(l *list.List) {\n\tl.PushFront(|\n}\n", "PushFront(v any) *list.Element", "v any"},
		{"own function", "package practice\n\n// Add sums two numbers.\nfunc Add(a, b int) int { return a + b }\n\nfunc F() {\n\t_ = Add(1, |)\n}\n", "Add(a int, b int) int", "b int"},
	} {
		t.Run(test.name, func(t *testing.T) {
			cursor := strings.Index(test.source, "|")
			signature := service.Signature(strings.Replace(test.source, "|", "", 1), cursor)
			if signature == nil {
				t.Fatal("no signature")
			}
			if signature.Label != test.label {
				t.Errorf("label = %q, want %q", signature.Label, test.label)
			}
			if signature.Active < 0 {
				t.Fatalf("no active parameter")
			}
			span := signature.Parameters[signature.Active]
			if got := signature.Label[span[0]:span[1]]; got != test.activeParam {
				t.Errorf("active = %q, want %q", got, test.activeParam)
			}
		})
	}
	for _, source := range []string{
		"package practice\n\nfunc F(s []int) {\n\t_ = len(|\n}\n",
		"package practice\n\nfunc F() {\n\t_ = int64(|\n}\n",
		"package practice\n\nfunc F() {\n\t_ = []int{1, |}\n}\n",
		"package practice\n\nfunc F() {\n\t|\n}\n",
	} {
		cursor := strings.Index(source, "|")
		if signature := service.Signature(strings.Replace(source, "|", "", 1), cursor); signature != nil {
			t.Errorf("no signature expected for %q, got %+v", source, signature)
		}
	}
}

func TestHoverDocs(t *testing.T) {
	service := newTestService(t)
	source := "package practice\n\nimport (\n\t\"container/list\"\n\t\"slices\"\n)\n\n// Cache keeps the newest entries.\ntype Cache struct {\n\torder *list.List // most recent first\n}\n\nfunc F(c *Cache, s []int) {\n\tc.order.PushFront(1)\n\tslices.Sort(s)\n}\n"
	for word, want := range map[string]string{
		"PushFront(1)": "inserts a new element e with value v at the front",
		"Sort(s)":      "sorts a slice of any ordered type in ascending order",
		"Cache, s":     "Cache keeps the newest entries.",
		"order.Push":   "most recent first",
	} {
		hover := service.Hover(source, strings.Index(source, word)+1)
		if hover == nil || !strings.Contains(hover.Doc, want) {
			t.Errorf("hover on %q = %+v, want doc containing %q", word, hover, want)
		}
	}
}

func TestReferences(t *testing.T) {
	service := newTestService(t)
	service.SetTest("package practice\n\nimport \"testing\"\n\nfunc TestSum(t *testing.T) {\n\t_ = Sum([]int{1})\n}\n")
	defer service.SetTest("")
	source := "package practice\n\ntype pair struct{ total int }\n\nfunc Sum(values []int) int {\n\tresult := pair{}\n\tfor _, value := range values {\n\t\tresult.total += value\n\t}\n\treturn result.total\n}\n"
	at := func(word string, occurrence int) int {
		index := -1
		for range occurrence {
			index += 1 + strings.Index(source[index+1:], word)
		}
		return index + 1
	}
	local := service.References(source, at("result", 2))
	if local == nil || len(local.Spans) != 3 || !local.Renamable || local.Definition == nil || local.Definition.From != strings.Index(source, "result") {
		t.Fatalf("local variable: %+v", local)
	}
	field := service.References(source, at("total", 1))
	if field == nil || len(field.Spans) != 3 || !field.Renamable {
		t.Errorf("field: %+v", field)
	}
	if called := service.References(source, at("Sum", 1)); called == nil || called.Renamable || called.Reason != "tests" {
		t.Errorf("function the tests call: %+v", called)
	}
	if builtin := service.References(source, at("int", 1)); builtin == nil || builtin.Renamable {
		t.Errorf("predeclared type: %+v", builtin)
	}
	if none := service.References(source, at("for", 1)); none != nil {
		t.Errorf("keyword: %+v", none)
	}
}
