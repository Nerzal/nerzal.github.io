package clientoptions_test

import (
	"context"
	"encoding/json"
	"go/ast"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"net"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"nerzal.github.io/interview/api-design/001-client-options/solution_config"
	"nerzal.github.io/interview/api-design/001-client-options/solution_options"
)

// Consumer code written against the v1 API (problem/client.go). It must keep compiling
// against every solution marked valid, and must stop compiling against the invalid one.
var consumers = map[string]string{
	"call site": `package consumer
import (
	"log"
	"time"
	client "example.com/client"
)
func Connect(logger *log.Logger) (client.ClientInterface, error) {
	return client.NewClient("localhost:9000", "user", "secret", time.Second, 3, true, logger)
}`,
	"fake implementing the interface": `package consumer
import client "example.com/client"
type fake struct{}
func (fake) Query(query string) ([]string, error) { return nil, nil }
func (fake) Close() error                         { return nil }
var _ client.ClientInterface = fake{}`,
}

type solutionChoice struct {
	ID    string `json:"id"`
	Valid bool   `json:"valid"`
	File  string `json:"file"`
}

func choicesFromJSON(t *testing.T) []solutionChoice {
	t.Helper()
	raw, err := os.ReadFile("exercise.json")
	if err != nil {
		t.Fatal(err)
	}
	var content struct {
		Steps []struct {
			Type    string           `json:"type"`
			Choices []solutionChoice `json:"choices"`
		} `json:"steps"`
	}
	if err := json.Unmarshal(raw, &content); err != nil {
		t.Fatal(err)
	}
	for _, current := range content.Steps {
		if current.Type == "single-choice" {
			return current.Choices
		}
	}
	t.Fatal("exercise.json has no single-choice step")
	return nil
}

// packageImporter serves the package under test as "example.com/client" and everything else from GOROOT source.
type packageImporter struct {
	client   *types.Package
	fallback types.Importer
}

func (p packageImporter) Import(path string) (*types.Package, error) {
	if path == "example.com/client" {
		return p.client, nil
	}
	return p.fallback.Import(path)
}

func parseDirectory(t *testing.T, fileSet *token.FileSet, directory string) []*ast.File {
	t.Helper()
	entries, err := os.ReadDir(directory)
	if err != nil {
		t.Fatal(err)
	}
	var files []*ast.File
	for _, entry := range entries {
		if strings.HasSuffix(entry.Name(), ".go") && !strings.HasSuffix(entry.Name(), "_test.go") {
			files = append(files, parseFile(t, fileSet, filepath.Join(directory, entry.Name()), nil))
		}
	}
	return files
}

func parseFile(t *testing.T, fileSet *token.FileSet, name string, source any) *ast.File {
	t.Helper()
	file, err := parser.ParseFile(fileSet, name, source, 0)
	if err != nil {
		t.Fatal(err)
	}
	return file
}

// consumerErrors type-checks the consumer source against the package in directory and returns the compile errors.
func consumerErrors(t *testing.T, directory, source string) []error {
	t.Helper()
	fileSet := token.NewFileSet()
	standardLibrary := importer.ForCompiler(fileSet, "source", nil)
	client, err := (&types.Config{Importer: standardLibrary}).Check("example.com/client", fileSet, parseDirectory(t, fileSet, directory), nil)
	if err != nil {
		t.Fatalf("%s does not compile on its own: %v", directory, err)
	}
	var problems []error
	config := types.Config{Importer: packageImporter{client, standardLibrary}, Error: func(err error) { problems = append(problems, err) }}
	_, _ = config.Check("consumer", fileSet, []*ast.File{parseFile(t, fileSet, "consumer.go", source)}, nil)
	return problems
}

// The valid flags in exercise.json are only allowed to say "non-breaking" if the compiler agrees.
func TestValidFlagsMatchCompiler(t *testing.T) {
	choices := choicesFromJSON(t)
	directories := []string{"problem"}
	for _, item := range choices {
		directories = append(directories, filepath.Dir(item.File))
	}
	compiles := map[string]map[string]bool{}
	for _, directory := range directories {
		compiles[directory] = map[string]bool{}
		for name, source := range consumers {
			compiles[directory][name] = len(consumerErrors(t, directory, source)) == 0
		}
	}
	for name := range consumers {
		if !compiles["problem"][name] {
			t.Errorf("baseline: consumer %q must compile against problem/", name)
		}
	}
	for _, item := range choices {
		directory := filepath.Dir(item.File)
		for name := range consumers {
			if got := compiles[directory][name]; got != item.Valid {
				t.Errorf("choice %q (valid=%v): consumer %q compiles=%v against %s", item.ID, item.Valid, name, got, directory)
			}
		}
	}
}

func TestOptionsApplied(t *testing.T) {
	dialed := false
	server, peer := net.Pipe()
	defer server.Close()
	defer peer.Close()
	dialer := dialerFunc(func(context.Context, string, string) (net.Conn, error) { dialed = true; return server, nil })
	client, err := solution_options.New("localhost:9000", solution_options.WithCompression(solution_options.CompressionLZ4), solution_options.WithDialer(dialer))
	if err != nil {
		t.Fatal(err)
	}
	if client.Compression() != solution_options.CompressionLZ4 {
		t.Fatalf("compression = %q", client.Compression())
	}
	if err := client.Ping(context.Background()); err != nil || !dialed {
		t.Fatalf("custom dialer not used: dialed=%v err=%v", dialed, err)
	}
	if _, err := solution_options.New(""); err != solution_options.ErrInvalidAddress {
		t.Fatalf("err = %v", err)
	}
	if _, err := solution_options.NewClient("localhost:9000", "u", "p", time.Second, 1, true, nil); err != nil {
		t.Fatal(err)
	}
}

func TestConfigDefaultsAndLegacyConstructor(t *testing.T) {
	dialed := false
	server, peer := net.Pipe()
	defer server.Close()
	defer peer.Close()
	client, err := solution_config.Open(solution_config.Config{
		Addr:        "localhost:9000",
		Compression: solution_config.CompressionLZ4,
		Dialer:      dialerFunc(func(context.Context, string, string) (net.Conn, error) { dialed = true; return server, nil }),
	})
	if err != nil {
		t.Fatal(err)
	}
	if client.Compression() != solution_config.CompressionLZ4 || client.Ping(context.Background()) != nil || !dialed {
		t.Fatal("config fields not applied")
	}
	if _, err := solution_config.Open(solution_config.Config{}); err != solution_config.ErrInvalidAddress {
		t.Fatalf("err = %v", err)
	}
	legacy, _ := solution_config.NewClient("localhost:9000", "u", "p", time.Second, 1, false, nil)
	_ = legacy.Close()
	if _, err := legacy.Query("select 1"); err != solution_config.ErrClosed {
		t.Fatalf("err = %v", err)
	}
}

type dialerFunc func(ctx context.Context, network, address string) (net.Conn, error)

func (f dialerFunc) DialContext(ctx context.Context, network, address string) (net.Conn, error) {
	return f(ctx, network, address)
}
