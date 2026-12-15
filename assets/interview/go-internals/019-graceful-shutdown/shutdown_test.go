package shutdown_test

import (
	"context"
	"io"
	"net"
	"net/http"
	"testing"
	"time"

	problem "nerzal.github.io/interview/go-internals/019-graceful-shutdown/problem"
	fixed "nerzal.github.io/interview/go-internals/019-graceful-shutdown/solution_wait"
)

type scenario struct {
	cancel      context.CancelFunc
	runResult   chan error
	release     chan struct{}
	response    chan string
	handlerCtx  chan error
	clientError chan error
}

// Starts a server with one request that is blocked inside the handler, then cancels the run context.
func startWithRequestInFlight(t *testing.T, run func(context.Context, *http.Server, net.Listener) error) *scenario {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	state := &scenario{runResult: make(chan error, 1), release: make(chan struct{}), response: make(chan string, 1), handlerCtx: make(chan error, 1), clientError: make(chan error, 1)}
	started := make(chan struct{})
	server := &http.Server{Handler: http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		close(started)
		<-state.release
		state.handlerCtx <- request.Context().Err()
		_, _ = io.WriteString(writer, "ok")
	})}
	ctx, cancel := context.WithCancel(context.Background())
	state.cancel = cancel
	t.Cleanup(cancel)
	go func() { state.runResult <- run(ctx, server, listener) }()
	go func() {
		response, err := http.Get("http://" + listener.Addr().String())
		if err != nil {
			state.clientError <- err
			return
		}
		defer response.Body.Close()
		body, _ := io.ReadAll(response.Body)
		state.response <- string(body)
	}()
	<-started
	cancel()
	return state
}

// Run returns while the request is still blocked in its handler, so a main that exits now cuts the request.
func TestProblemReturnsWhileRequestIsInFlight(t *testing.T) {
	state := startWithRequestInFlight(t, problem.Run)
	if err := <-state.runResult; err != nil {
		t.Fatalf("Run: %v", err)
	}
	select {
	case body := <-state.response:
		t.Fatalf("request finished with %q before it was released", body)
	default:
	}
	close(state.release)
	if body := <-state.response; body != "ok" {
		t.Fatalf("body %q", body)
	}
}

func TestSolutionWaitsForTheRequest(t *testing.T) {
	state := startWithRequestInFlight(t, fixed.Run)
	select {
	case err := <-state.runResult:
		t.Fatalf("Run returned early with %v", err)
	case <-time.After(600 * time.Millisecond):
	}
	close(state.release)
	if err := <-state.runResult; err != nil {
		t.Fatalf("Run: %v", err)
	}
	if body := <-state.response; body != "ok" {
		t.Fatalf("body %q", body)
	}
	// Shutdown does not cancel the contexts of requests that are still running.
	if err := <-state.handlerCtx; err != nil {
		t.Fatalf("request context error: %v", err)
	}
}
