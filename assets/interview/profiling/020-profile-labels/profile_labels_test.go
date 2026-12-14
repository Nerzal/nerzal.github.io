package profilelabels_test

import (
	"context"
	"testing"

	"nerzal.github.io/interview/profiling/020-profile-labels/problem"
)

// round is the weighted request mix of one scheduling round.
var round = []problem.Request{
	{Tenant: "acme", Kind: "search", Units: 4},
	{Tenant: "acme", Kind: "report", Units: 2},
	{Tenant: "globex", Kind: "search", Units: 2},
	{Tenant: "globex", Kind: "report", Units: 1},
	{Tenant: "initech", Kind: "search", Units: 1},
}

func serve(rounds int) {
	ctx := context.Background()
	for range rounds {
		for _, request := range round {
			if request.Tenant == "initech" {
				problem.HandleUnlabelled(ctx, request)
				continue
			}
			problem.Handle(ctx, request)
		}
	}
}

func TestHandleIsDeterministic(t *testing.T) {
	ctx := context.Background()
	request := problem.Request{Tenant: "acme", Kind: "search", Units: 1}
	if problem.Handle(ctx, request) != problem.HandleUnlabelled(ctx, request) {
		t.Fatal("labels must not change the result")
	}
}

// TestWorkload exists to be profiled: see doc.go.
func TestWorkload(t *testing.T) {
	serve(250)
}
