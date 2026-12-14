package retrypolicyapi_test

import (
	"errors"
	"testing"

	problem "nerzal.github.io/interview/api-design/022-retry-policy-api/problem"
	hidden "nerzal.github.io/interview/api-design/022-retry-policy-api/solution_hidden"
	percall "nerzal.github.io/interview/api-design/022-retry-policy-api/solution_percall"
	policy "nerzal.github.io/interview/api-design/022-retry-policy-api/solution_policy"
)

const (
	// A comment in front hides the write keyword from a prefix check.
	commentedInsert = "/* audit */ INSERT INTO t VALUES (1)"
	selectStatement = "SELECT 1"
)

// v1 callers hold the client behind an interface with the old method set.
const oldConsumer = `package consumer
import r "example.com/retry"
type Execer interface{ Exec(string) error }
func Use(c *r.Client) Execer { return c }`

// flakyServer applies a statement and then reports a transient failure on the first call of each statement.
type flakyServer struct {
	transient error
	calls     map[string]int
}

func newFlakyServer(transient error) *flakyServer {
	return &flakyServer{transient: transient, calls: map[string]int{}}
}

func (s *flakyServer) Do(sql string) error {
	s.calls[sql]++
	if s.calls[sql] == 1 {
		return s.transient
	}
	return nil
}

// outcome counts how often the server ran a commented INSERT and a SELECT after one transient failure each.
type outcome struct{ insertRuns, selectRuns int }

func (o outcome) behavesSafely() bool { return o.insertRuns == 1 && o.selectRuns == 2 }

func TestProblemRunsTheInsertTwice(t *testing.T) {
	server := newFlakyServer(problem.ErrTransient)
	client := problem.New(server)
	_ = client.Exec(commentedInsert)
	if server.calls[commentedInsert] != 2 {
		t.Fatalf("expected the hidden retry to run the INSERT twice, got %d", server.calls[commentedInsert])
	}
}

func TestPolicyRetriesQueriesAndIdempotentWritesOnly(t *testing.T) {
	server := newFlakyServer(policy.ErrTransient)
	client := policy.New(server)
	if err := client.Exec(commentedInsert); !errors.Is(err, policy.ErrTransient) {
		t.Fatalf("Exec must surface the transient error, got %v", err)
	}
	if err := client.ExecIdempotent("UPDATE t SET a = 1"); err != nil {
		t.Fatalf("an idempotent write is retried, got %v", err)
	}
	if err := policy.New(newFlakyServer(policy.ErrTransient), policy.WithRetry(policy.Policy{MaxAttempts: 1})).Query(selectStatement); !errors.Is(err, policy.ErrTransient) {
		t.Fatalf("MaxAttempts 1 disables retries, got %v", err)
	}
}

func measure(exec, query func(string) error, server *flakyServer) outcome {
	_ = exec(commentedInsert)
	_ = query(selectStatement)
	return outcome{server.calls[commentedInsert], server.calls[selectStatement]}
}

// Valid means: a write is never repeated behind the caller's back, reads still are, and v1 callers compile.
func TestValidFlagsMatchSafeRetriesAndCompatibility(t *testing.T) {
	results := map[string]bool{}
	{
		server := newFlakyServer(policy.ErrTransient)
		c := policy.New(server)
		results["solution_policy"] = measure(func(s string) error { return c.Exec(s) }, c.Query, server).behavesSafely()
	}
	{
		server := newFlakyServer(percall.ErrTransient)
		c := percall.New(server)
		results["solution_percall"] = measure(func(s string) error { return c.Exec(s) }, c.Query, server).behavesSafely()
	}
	{
		server := newFlakyServer(hidden.ErrTransient)
		c := hidden.New(server)
		results["solution_hidden"] = measure(c.Exec, c.Query, server).behavesSafely()
	}
	for directory, valid := range validFlags(t) {
		good := results[directory] && compiles(t, directory, "example.com/retry", oldConsumer)
		if good != valid {
			t.Errorf("%s: valid=%v but safe=%v", directory, valid, results[directory])
		}
	}
}
