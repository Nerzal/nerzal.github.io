package middlewarehooks_test

import (
	"context"
	"go/ast"
	"go/parser"
	"go/types"
	"os"
	"path/filepath"
	"strings"
	"testing"

	problem "nerzal.github.io/interview/api-design/025-middleware-hooks/problem"
	funcs "nerzal.github.io/interview/api-design/025-middleware-hooks/solution_funcs"
	iface "nerzal.github.io/interview/api-design/025-middleware-hooks/solution_iface"
	optional "nerzal.github.io/interview/api-design/025-middleware-hooks/solution_optional"
)

type contextKey struct{}

// v1 consumers of each design, written against what that design offers.
var consumers = map[string]string{
	"solution_funcs": `package consumer
import ("context"; h "example.com/hooks")
func Use() *h.Client {
	return h.New(h.WithHooks(h.Hooks{QueryEnd: func(context.Context, h.QueryInfo) {}}))
}`,
	"solution_iface": `package consumer
import ("context"; h "example.com/hooks")
type tracer struct{}
func (tracer) QueryStart(ctx context.Context, _ string) context.Context { return ctx }
func (tracer) QueryEnd(context.Context, h.QueryInfo) {}
func Use() *h.Client { return h.New(h.WithTracer(tracer{})) }`,
	"solution_optional": `package consumer
import ("context"; h "example.com/hooks")
type tracer struct{}
func (tracer) QueryStart(ctx context.Context, _ string) context.Context { return ctx }
func (tracer) QueryEnd(context.Context, h.QueryInfo) {}
func Use() *h.Client { return h.New(h.WithTracer(tracer{})) }`,
}

// growth is the edit a maintainer makes to report a new event (connect) with each design's own mechanism.
var growth = map[string][][2]string{
	"solution_funcs":    {{"QueryEnd   func(ctx context.Context, info QueryInfo)", "QueryEnd   func(ctx context.Context, info QueryInfo)\n\tConnectStart func(ctx context.Context) context.Context"}},
	"solution_iface":    {{"QueryEnd(ctx context.Context, info QueryInfo)\n}", "QueryEnd(ctx context.Context, info QueryInfo)\n\tConnectStart(ctx context.Context) context.Context\n}"}, {"type nopTracer struct{}", "type nopTracer struct{}\n\nfunc (nopTracer) ConnectStart(ctx context.Context) context.Context { return ctx }"}},
	"solution_optional": {{"// PingTracer is implemented", "// ConnectTracer is implemented by tracers that want connect events.\ntype ConnectTracer interface {\n\tConnectStart(ctx context.Context) context.Context\n}\n\n// PingTracer is implemented"}},
}

// survivesGrowth type-checks the old consumer against the library after the growth edit.
func survivesGrowth(t *testing.T, directory string) bool {
	t.Helper()
	paths, _ := filepath.Glob(filepath.Join(directory, "*.go"))
	var files []*ast.File
	applied := false
	for _, path := range paths {
		raw, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		source := string(raw)
		for _, edit := range growth[directory] {
			if strings.Contains(source, edit[0]) {
				source = strings.Replace(source, edit[0], edit[1], 1)
				applied = true
			}
		}
		file, err := parser.ParseFile(fileSet, path, source, 0)
		if err != nil {
			t.Fatal(err)
		}
		files = append(files, file)
	}
	if !applied {
		t.Fatalf("%s: the growth edit found nothing to change", directory)
	}
	library, err := (&types.Config{Importer: stdlib}).Check("example.com/hooks", fileSet, files, nil)
	if err != nil {
		t.Fatalf("%s: grown library does not compile: %v", directory, err)
	}
	consumer, err := parser.ParseFile(fileSet, "consumer.go", consumers[directory], 0)
	if err != nil {
		t.Fatal(err)
	}
	failed := false
	config := types.Config{Importer: libraryImporter{"example.com/hooks", library}, Error: func(error) { failed = true }}
	_, _ = config.Check("consumer", fileSet, []*ast.File{consumer}, nil)
	return !failed
}

func TestProblemUsesAProcessWideTracerAndLeaksTheStatement(t *testing.T) {
	spy := &spanSpy{}
	problem.DefaultTracer = spy
	defer func() { problem.DefaultTracer = nil }()
	_ = problem.New().Query(context.Background(), "SELECT secret")
	if len(spy.attributes) != 1 || spy.attributes[0] != "db.statement=SELECT secret" || !spy.ended {
		t.Fatalf("unexpected span activity: %+v", spy)
	}
}

type spanSpy struct {
	attributes []string
	ended      bool
}

func (s *spanSpy) StartSpan(ctx context.Context, _ string) (context.Context, problem.Span) {
	return ctx, s
}
func (s *spanSpy) SetAttribute(key, value string) { s.attributes = append(s.attributes, key+"="+value) }
func (s *spanSpy) RecordError(error)              {}
func (s *spanSpy) End()                           { s.ended = true }

func TestFuncsPassTheStartContextToEndAndSkipNilHooks(t *testing.T) {
	var seen any
	var failure error
	client := funcs.New(funcs.WithHooks(funcs.Hooks{
		QueryStart: func(ctx context.Context, _ string) context.Context {
			return context.WithValue(ctx, contextKey{}, "span")
		},
		QueryEnd: func(ctx context.Context, info funcs.QueryInfo) { seen, failure = ctx.Value(contextKey{}), info.Err },
	}))
	if err := client.Query(context.Background(), "bad"); err == nil || failure != err || seen != "span" {
		t.Fatalf("QueryEnd must see the context from QueryStart and the error, got %v %v", seen, failure)
	}
	if err := funcs.New().Query(context.Background(), "ok"); err != nil {
		t.Fatalf("a client without hooks works: %v", err)
	}
	if err := funcs.New(funcs.WithHooks(funcs.Hooks{QueryEnd: func(context.Context, funcs.QueryInfo) {}})).Query(context.Background(), "ok"); err != nil {
		t.Fatalf("a Hooks value with only some fields works: %v", err)
	}
}

type ifaceTracer struct{ ended bool }

func (s *ifaceTracer) QueryStart(ctx context.Context, _ string) context.Context {
	return context.WithValue(ctx, contextKey{}, "span")
}
func (s *ifaceTracer) QueryEnd(ctx context.Context, _ iface.QueryInfo) {
	s.ended = ctx.Value(contextKey{}) == "span"
}

func TestInterfaceTracerWorksAndNilIsSafe(t *testing.T) {
	spy := &ifaceTracer{}
	_ = iface.New(iface.WithTracer(spy)).Query(context.Background(), "ok")
	if !spy.ended {
		t.Fatal("QueryEnd must see the context from QueryStart")
	}
	if err := iface.New().Query(context.Background(), "ok"); err != nil {
		t.Fatal(err)
	}
}

type pingingTracer struct{ pings int }

func (p *pingingTracer) QueryStart(ctx context.Context, _ string) context.Context { return ctx }
func (p *pingingTracer) QueryEnd(context.Context, optional.QueryInfo)             {}
func (p *pingingTracer) PingEnd(context.Context, error)                           { p.pings++ }

// wrapper embeds the Tracer interface, which hides every optional method of the wrapped value.
type wrapper struct{ optional.Tracer }

func TestOptionalInterfaceIsLostByWrappers(t *testing.T) {
	inner := &pingingTracer{}
	_ = optional.New(optional.WithTracer(inner)).Ping(context.Background())
	_ = optional.New(optional.WithTracer(wrapper{inner})).Ping(context.Background())
	if inner.pings != 1 {
		t.Fatalf("the wrapped tracer silently lost PingEnd, want 1 ping, got %d", inner.pings)
	}
}

// Valid means: a v1 consumer still compiles after the design's own growth step.
func TestValidFlagsMatchGrowthCompatibility(t *testing.T) {
	for directory, valid := range validFlags(t) {
		if got := survivesGrowth(t, directory); got != valid {
			t.Errorf("%s: valid=%v but survivesGrowth=%v", directory, valid, got)
		}
	}
}
