package optin_test

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"runtime"
	"strconv"
	"testing"

	problem "nerzal.github.io/interview/api-design/031-gocloak-opt-in-option/problem"
	deflt "nerzal.github.io/interview/api-design/031-gocloak-opt-in-option/solution_default"
	optin "nerzal.github.io/interview/api-design/031-gocloak-opt-in-option/solution_optin"
	wrap "nerzal.github.io/interview/api-design/031-gocloak-opt-in-option/solution_wrap"
)

// Consumer code written against problem/client.go. It must keep compiling.
var consumers = map[string]string{
	"constructor": `package consumer
import c "example.com/client"
func Make() *c.Client { return c.New() }`,
	"tune the transport": `package consumer
import ("crypto/tls"; "net/http"; c "example.com/client")
func Tune(client *c.Client) {
	client.Transport().TLSClientConfig = &tls.Config{MinVersion: tls.VersionTLS12}
	client.Transport().Proxy = http.ProxyFromEnvironment
}`,
}

type api interface {
	Get(context.Context, string) ([]byte, error)
	OnAfterResponse(func(*http.Response, []byte))
	SetDebug(func(string))
}

// observed is what a user with a tracing hook and debug logging sees after the library upgrade.
type observed struct {
	hookRuns  int
	debugSeen bool
	body      int
}

func observe(t *testing.T, client api, server *httptest.Server) observed {
	t.Helper()
	var result observed
	client.OnAfterResponse(func(*http.Response, []byte) { result.hookRuns++ })
	client.SetDebug(func(string) { result.debugSeen = true })
	body, err := client.Get(context.Background(), server.URL)
	if err != nil {
		t.Fatal(err)
	}
	result.body = len(body)
	return result
}

func testServer(size int) *httptest.Server {
	payload := bytes.Repeat([]byte("x"), size)
	return httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, _ *http.Request) {
		// Without Content-Length the server falls back to chunked encoding for large bodies, and no size is known.
		writer.Header().Set("Content-Length", strconv.Itoa(len(payload)))
		_, _ = writer.Write(payload)
	}))
}

func allocatedBytes(t *testing.T, client api, server *httptest.Server) uint64 {
	t.Helper()
	var before, after runtime.MemStats
	runtime.GC()
	runtime.ReadMemStats(&before)
	for range 5 {
		if _, err := client.Get(context.Background(), server.URL); err != nil {
			t.Fatal(err)
		}
	}
	runtime.ReadMemStats(&after)
	return (after.TotalAlloc - before.TotalAlloc) / 5
}

func TestDefaultsOfEachSolution(t *testing.T) {
	server := testServer(470_000)
	defer server.Close()
	for name, client := range map[string]api{"problem": problem.New(), "optin": optin.New(), "wrap": wrap.New()} {
		if got := observe(t, client, server); got != (observed{hookRuns: 1, debugSeen: true, body: 470_000}) {
			t.Errorf("%s: %+v, hooks and debug must still see the response", name, got)
		}
	}
	if got := observe(t, deflt.New(), server); got.hookRuns != 0 || got.debugSeen || got.body != 470_000 {
		t.Errorf("default direct read: %+v, want the same body but no hook and no debug output", got)
	}
}

func TestOptInTradesHooksForBytes(t *testing.T) {
	server := testServer(470_000)
	defer server.Close()
	direct := optin.New(optin.WithDirectBodyRead())
	if got := observe(t, direct, server); got.hookRuns != 0 || got.debugSeen || got.body != 470_000 {
		t.Fatalf("opted in: %+v", got)
	}
	chunked, pooled := allocatedBytes(t, problem.New(), server), allocatedBytes(t, optin.New(optin.WithDirectBodyRead()), server)
	t.Logf("per call: chunked %d bytes, direct %d bytes", chunked, pooled)
	if pooled >= chunked/2 {
		t.Errorf("direct read allocates %d bytes, chunked %d: want less than half", pooled, chunked)
	}
}

func TestEmptyAndSmallBodies(t *testing.T) {
	for _, size := range []int{0, 1, 511, 512, 513} {
		server := testServer(size)
		body, err := optin.New(optin.WithDirectBodyRead()).Get(context.Background(), server.URL)
		server.Close()
		if err != nil || len(body) != size {
			t.Errorf("size %d: got %d bytes, err %v", size, len(body), err)
		}
	}
}

// Valid means: existing users keep compiling, and their hooks and debug logging still see responses by default.
func TestValidFlagsMatchBehaviour(t *testing.T) {
	server := testServer(1000)
	defer server.Close()
	clients := map[string]api{"solution_optin": optin.New(), "solution_default": deflt.New(), "solution_wrap": wrap.New()}
	for directory, valid := range validFlags(t) {
		compile := true
		for _, source := range consumers {
			compile = compile && compiles(t, directory, "example.com/client", source)
		}
		seen := observe(t, clients[directory], server)
		if got := compile && seen.hookRuns == 1 && seen.debugSeen; got != valid {
			t.Errorf("%s: valid=%v but compiles=%v and %+v", directory, valid, compile, seen)
		}
	}
}
