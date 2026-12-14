package observabilitysurface_test

import (
	"go/ast"
	"go/parser"
	"go/types"
	"os"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"

	problem "nerzal.github.io/interview/api-design/029-observability-surface/problem"
	expvarStats "nerzal.github.io/interview/api-design/029-observability-surface/solution_expvar"
	observer "nerzal.github.io/interview/api-design/029-observability-surface/solution_observer"
	snapshot "nerzal.github.io/interview/api-design/029-observability-surface/solution_snapshot"
)

const (
	workers     = 8
	perWorker   = 100
	wantRequest = workers * perWorker
)

var nextName atomic.Int64

// uniqueName keeps the process-wide expvar registry free of collisions between runs of the same test.
func uniqueName() string { return "client" + strconv.FormatInt(nextName.Add(1), 10) }

// concurrently runs work on several goroutines and waits for all of them.
func concurrently(work func()) {
	var group sync.WaitGroup
	for range workers {
		group.Go(func() {
			for range perWorker {
				work()
			}
		})
	}
	group.Wait()
}

// observed is what a monitoring integration can rely on.
type observed struct {
	exactUnderConcurrency bool // the numbers the user sees equal the work done
	twoClientsCoexist     bool // a program may create several clients
}

func (o observed) valid() bool { return o.exactUnderConcurrency && o.twoClientsCoexist }

func panics(work func()) (panicked bool) {
	defer func() { panicked = recover() != nil }()
	work()
	return false
}

func observeSnapshot() observed {
	client := snapshot.New()
	concurrently(func() { client.Do(false) })
	return observed{
		exactUnderConcurrency: client.Stats().Requests == wantRequest,
		twoClientsCoexist:     !panics(func() { snapshot.New(); snapshot.New() }),
	}
}

func observeObserver() observed {
	var requests atomic.Int64
	client := observer.New(observer.WithObserver(func(observer.Event) { requests.Add(1) }))
	concurrently(func() { client.Do(false) })
	return observed{
		exactUnderConcurrency: requests.Load() == wantRequest,
		twoClientsCoexist:     !panics(func() { observer.New(); observer.New() }),
	}
}

func observeExpvar() observed {
	client := expvarStats.New(uniqueName())
	concurrently(func() { client.Do(false) })
	return observed{
		exactUnderConcurrency: true, // expvar.Int is atomic
		twoClientsCoexist:     !panics(func() { name := uniqueName(); expvarStats.New(name); expvarStats.New(name) }),
	}
}

func TestProblemSharesItsInternalCounters(t *testing.T) {
	client := problem.New()
	client.Do(true)
	client.Stats.Requests = 0 // a dashboard helper "resets" the counter
	if client.Stats.Errors != 1 || client.Stats.Requests != 0 {
		t.Fatal("the exported pointer lets callers change the client's own counters")
	}
}

func TestSnapshotIsACopy(t *testing.T) {
	client := snapshot.New()
	client.Do(true)
	copied := client.Stats()
	copied.Requests = 99
	if client.Stats().Requests != 1 || client.Stats().Errors != 1 {
		t.Fatal("changing a returned snapshot must not change the client")
	}
}

func TestExpvarNameCollisionPanicsWithTheRegistryMessage(t *testing.T) {
	defer func() {
		recovered := recover()
		if recovered == nil || !strings.Contains(strings.ToLower(strings.TrimSpace(toString(recovered))), "reuse of exported var name") {
			t.Fatalf("want a panic about reusing an exported var name, got %v", recovered)
		}
	}()
	name := uniqueName()
	expvarStats.New(name)
	expvarStats.New(name)
}

func toString(value any) string {
	if text, ok := value.(string); ok {
		return text
	}
	if err, ok := value.(error); ok {
		return err.Error()
	}
	return ""
}

// Valid means: counts are exact under concurrency, and several clients can live in one process.
func TestValidFlagsMatchObservability(t *testing.T) {
	results := map[string]observed{
		"solution_snapshot": observeSnapshot(),
		"solution_observer": observeObserver(),
		"solution_expvar":   observeExpvar(),
	}
	for directory, valid := range validFlags(t) {
		if got := results[directory]; got.valid() != valid {
			t.Errorf("%s: valid=%v but %+v", directory, valid, got)
		}
	}
}

// Adding a slice field to a returned struct breaks callers that compare whole values with ==.
const comparingConsumer = `package consumer
import s "example.com/stats"
func Same(a, b s.Stats) bool { return a == b }`

func TestGrowingStatsWithASliceBreaksComparison(t *testing.T) {
	if !compiles(t, "solution_snapshot", "example.com/stats", comparingConsumer) {
		t.Fatal("with only integer fields, Stats values are comparable")
	}
	grown := strings.Replace(readFile(t, "solution_snapshot/client.go"), "InFlight int64\n}", "InFlight int64\n\tLatency  []int64\n}", 1)
	if !strings.Contains(grown, "Latency") {
		t.Fatal("the growth edit found nothing to change")
	}
	if compilesSource(t, grown, comparingConsumer) {
		t.Fatal("a slice field must make Stats non-comparable and break == in callers")
	}
}

func readFile(t *testing.T, path string) string {
	t.Helper()
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(raw)
}

// compilesSource type-checks the library from source text, then the consumer against it.
func compilesSource(t *testing.T, library, consumer string) bool {
	t.Helper()
	libraryFile, err := parser.ParseFile(fileSet, "library.go", library, 0)
	if err != nil {
		t.Fatal(err)
	}
	checked, err := (&types.Config{Importer: stdlib}).Check("example.com/stats", fileSet, []*ast.File{libraryFile}, nil)
	if err != nil {
		t.Fatal(err)
	}
	consumerFile, err := parser.ParseFile(fileSet, "consumer.go", consumer, 0)
	if err != nil {
		t.Fatal(err)
	}
	failed := false
	config := types.Config{Importer: libraryImporter{"example.com/stats", checked}, Error: func(error) { failed = true }}
	_, _ = config.Check("consumer", fileSet, []*ast.File{consumerFile}, nil)
	return !failed
}
