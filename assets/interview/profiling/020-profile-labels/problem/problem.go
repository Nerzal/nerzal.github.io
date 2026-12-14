// Package problem serves requests for several tenants and two query kinds. All requests burn CPU in the same function, spin.
package problem

import (
	"context"
	"runtime/pprof"
)

// Request is one unit of work for a tenant.
type Request struct {
	Tenant string
	Kind   string // "search" or "report"
	Units  int
}

// Handle labels the CPU samples of this request with its tenant and query kind.
func Handle(ctx context.Context, request Request) uint64 {
	var result uint64
	pprof.Do(ctx, pprof.Labels("tenant", request.Tenant, "query", request.Kind), func(context.Context) {
		result = spin(request.Units)
	})
	return result
}

// HandleUnlabelled builds the labels, but never applies them to the goroutine.
func HandleUnlabelled(ctx context.Context, request Request) uint64 {
	_ = pprof.WithLabels(ctx, pprof.Labels("tenant", request.Tenant, "query", request.Kind))
	return spin(request.Units)
}

// spin is the shared CPU work: about one millisecond per unit.
func spin(units int) uint64 {
	value := uint64(88172645463325252)
	for range units * 1_000_000 {
		value ^= value << 13
		value ^= value >> 7
		value ^= value << 17
	}
	return value
}
