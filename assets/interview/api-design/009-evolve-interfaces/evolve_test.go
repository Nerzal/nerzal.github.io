package evolveinterfaces_test

import (
	"encoding/json"
	"go/ast"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"nerzal.github.io/interview/api-design/009-evolve-interfaces/solution_optional"
)

// Consumers written against problem/store.go.
var consumers = map[string]string{
	"user fake implements Store": `package consumer
import store "example.com/store"
type fake struct{}
func (fake) Get(key string) (string, error) { return "", nil }
func (fake) Put(key, value string) error    { return nil }
var _ store.Store = fake{}`,
	"user fake passed to Sync": `package consumer
import store "example.com/store"
type fake struct{}
func (fake) Get(key string) (string, error) { return "", nil }
func (fake) Put(key, value string) error    { return nil }
func Use() error { return store.Sync(fake{}, fake{}, []string{"a"}) }`,
	"Sync stored in a function variable": `package consumer
import store "example.com/store"
var sync func(dst, src store.Store, keys []string) error = store.Sync`,
}

var (
	fileSet = token.NewFileSet()
	stdlib  = importer.ForCompiler(fileSet, "source", nil)
)

type libraryImporter struct{ library *types.Package }

func (i libraryImporter) Import(path string) (*types.Package, error) {
	if path == "example.com/store" {
		return i.library, nil
	}
	return stdlib.Import(path)
}

func compiles(t *testing.T, directory, source string) bool {
	t.Helper()
	entries, err := os.ReadDir(directory)
	if err != nil {
		t.Fatal(err)
	}
	var files []*ast.File
	for _, entry := range entries {
		if strings.HasSuffix(entry.Name(), ".go") {
			file, err := parser.ParseFile(fileSet, filepath.Join(directory, entry.Name()), nil, 0)
			if err != nil {
				t.Fatal(err)
			}
			files = append(files, file)
		}
	}
	library, err := (&types.Config{Importer: stdlib}).Check("example.com/store", fileSet, files, nil)
	if err != nil {
		t.Fatalf("%s does not compile on its own: %v", directory, err)
	}
	consumer, err := parser.ParseFile(fileSet, "consumer.go", source, 0)
	if err != nil {
		t.Fatal(err)
	}
	failed := false
	config := types.Config{Importer: libraryImporter{library}, Error: func(error) { failed = true }}
	_, _ = config.Check("consumer", fileSet, []*ast.File{consumer}, nil)
	return !failed
}

func TestValidFlagsMatchCompiler(t *testing.T) {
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
	for name, source := range consumers {
		if !compiles(t, "problem", source) {
			t.Fatalf("baseline: consumer %q must compile against problem/", name)
		}
	}
	for _, current := range content.Steps {
		for _, item := range current.Choices {
			directory := filepath.Dir(item.File)
			allCompile := true
			for name, source := range consumers {
				ok := compiles(t, directory, source)
				allCompile = allCompile && ok
				t.Logf("%s: consumer %q compiles=%v", directory, name, ok)
			}
			if allCompile != item.Valid {
				t.Errorf("%s: valid=%v but all consumers compile=%v", directory, item.Valid, allCompile)
			}
		}
	}
}

type countingStore struct {
	data  map[string]string
	gets  int
	batch int
}

func (s *countingStore) Get(key string) (string, error) { s.gets++; return s.data[key], nil }
func (s *countingStore) Put(key, value string) error    { s.data[key] = value; return nil }

type batchStore struct{ countingStore }

func (s *batchStore) GetMany(keys []string) (map[string]string, error) {
	s.batch++
	values := map[string]string{}
	for _, key := range keys {
		values[key] = s.data[key]
	}
	return values, nil
}

func TestSyncUpgradesToBatchWhenAvailable(t *testing.T) {
	keys := []string{"a", "b", "c"}
	plain := &countingStore{data: map[string]string{"a": "1", "b": "2", "c": "3"}}
	dst := &countingStore{data: map[string]string{}}
	if err := solution_optional.Sync(dst, plain, keys); err != nil || plain.gets != 3 || len(dst.data) != 3 {
		t.Fatalf("plain store: gets=%d err=%v", plain.gets, err)
	}
	batching := &batchStore{countingStore{data: map[string]string{"a": "1", "b": "2", "c": "3"}}}
	if err := solution_optional.Sync(&countingStore{data: map[string]string{}}, batching, keys); err != nil || batching.batch != 1 || batching.gets != 0 {
		t.Fatalf("batching store: batch calls=%d gets=%d err=%v", batching.batch, batching.gets, err)
	}
}

// A wrapper that embeds the Store interface hides optional methods of the value inside it.
// This is why io.WriterTo-style upgrades need wrappers to forward them explicitly.
func TestWrapperHidesOptionalInterface(t *testing.T) {
	type logged struct{ solution_optional.Store }
	inner := &batchStore{countingStore{data: map[string]string{"a": "1"}}}
	var wrapped solution_optional.Store = logged{inner}
	if _, ok := wrapped.(solution_optional.BatchGetter); ok {
		t.Fatal("the wrapper must not satisfy BatchGetter")
	}
	if _, ok := solution_optional.Store(inner).(solution_optional.BatchGetter); !ok {
		t.Fatal("the inner store does")
	}
	if err := solution_optional.Sync(&countingStore{data: map[string]string{}}, wrapped, []string{"a"}); err != nil || inner.batch != 0 {
		t.Fatalf("Sync must fall back to Get through the wrapper: batch=%d err=%v", inner.batch, err)
	}
}

type emptyBatch struct{ countingStore }

func (emptyBatch) GetMany([]string) (map[string]string, error) { return map[string]string{}, nil }

func TestSyncReportsKeysMissingFromBatch(t *testing.T) {
	source := &emptyBatch{countingStore{data: map[string]string{}}}
	if err := solution_optional.Sync(&countingStore{data: map[string]string{}}, source, []string{"x"}); err == nil {
		t.Fatal("a key missing from the batch result must be reported")
	}
}

// go.mod is where module-level compatibility is expressed. go mod edit -json shows how the go command reads it.
func TestGoModRetractDeprecatedAndMajorSuffix(t *testing.T) {
	goMod := "// Deprecated: use example.com/store/v2 instead.\nmodule example.com/store\n\ngo 1.27\n\nretract v1.2.0 // Store gained GetMany, which broke user implementations.\n"
	path := filepath.Join(t.TempDir(), "go.mod")
	if err := os.WriteFile(path, []byte(goMod), 0o644); err != nil {
		t.Fatal(err)
	}
	output, err := exec.Command("go", "mod", "edit", "-json", path).Output()
	if err != nil {
		t.Fatal(err)
	}
	var parsed struct {
		Module  struct{ Path, Deprecated string }
		Retract []struct{ Low, High, Rationale string }
	}
	if err := json.Unmarshal(output, &parsed); err != nil {
		t.Fatal(err)
	}
	if parsed.Module.Deprecated != "use example.com/store/v2 instead." || len(parsed.Retract) != 1 || parsed.Retract[0].Low != "v1.2.0" || parsed.Retract[0].Rationale == "" {
		t.Fatalf("parsed = %+v", parsed)
	}
	v2 := filepath.Join(t.TempDir(), "go.mod")
	if err := os.WriteFile(v2, []byte("module example.com/store/v2\n\ngo 1.27\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if output, err := exec.Command("go", "mod", "edit", "-json", v2).CombinedOutput(); err != nil || !strings.Contains(string(output), "example.com/store/v2") {
		t.Fatalf("v2 module path rejected: %v %s", err, output)
	}
}
