package httpswap_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	keep "nerzal.github.io/interview/api-design/033-gocloak-http-client-swap/solution_keep"
)

// Consumer code written against problem/client.go: the three things the RestyClient() accessor is used for.
var consumers = map[string]string{
	"proxy and TLS settings": `package consumer
import ("crypto/tls"; "net/http"; c "example.com/client")
func Configure(client *c.Client) {
	client.RestyClient().Transport().Proxy = http.ProxyFromEnvironment
	client.RestyClient().Transport().TLSClientConfig = &tls.Config{MinVersion: tls.VersionTLS12}
}`,
	"tracing wrapper": `package consumer
import ("net/http"; c "example.com/client")
type tracing struct{ next http.RoundTripper }
func (t tracing) RoundTrip(request *http.Request) (*http.Response, error) { return t.next.RoundTrip(request) }
func Trace(client *c.Client) { client.RestyClient().SetTransport(tracing{client.RestyClient().Transport()}) }`,
	"own resty client": `package consumer
import c "example.com/client"
func Replace(client *c.Client) { client.SetRestyClient(c.NewResty()) }`,
}

// tracing is what a user's OpenTelemetry-style wrapper looks like: it only needs an http.RoundTripper.
type tracing struct {
	next  http.RoundTripper
	calls *int
}

func (t tracing) RoundTrip(request *http.Request) (*http.Response, error) {
	*t.calls++
	return t.next.RoundTrip(request)
}

func TestUsersTracingWrapperSeesEveryRequest(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, _ *http.Request) { _, _ = writer.Write([]byte("ok")) }))
	defer server.Close()
	client := keep.New()
	calls := 0
	client.RestyClient().SetTransport(tracing{client.RestyClient().Transport(), &calls})
	if body, err := client.Get(context.Background(), server.URL); err != nil || string(body) != "ok" || calls != 1 {
		t.Fatalf("body %q err %v calls %d", body, err, calls)
	}
}

// The fasthttp-style client is no http.RoundTripper, so net/http middleware cannot be put around it.
func TestFastClientIsNoRoundTripper(t *testing.T) {
	const asRoundTripper = `package consumer
import ("net/http"; c "example.com/client")
var _ http.RoundTripper = (*c.FastClient)(nil)`
	if compiles(t, "solution_fasthttp", "example.com/client", asRoundTripper) {
		t.Fatal("FastClient must not satisfy http.RoundTripper")
	}
}

// Valid means every consumer written against RestyClient() still compiles.
func TestValidFlagsMatchCompiler(t *testing.T) {
	for directory, valid := range validFlags(t) {
		got := true
		for name, source := range consumers {
			if !compiles(t, directory, "example.com/client", source) {
				got = false
				t.Logf("%s: %q no longer compiles", directory, name)
			}
		}
		if got != valid {
			t.Errorf("%s: valid=%v but all consumers compile=%v", directory, valid, got)
		}
	}
	if !compiles(t, "problem", "example.com/client", consumers["tracing wrapper"]) {
		t.Fatal("baseline: the consumers must compile against problem/")
	}
}
