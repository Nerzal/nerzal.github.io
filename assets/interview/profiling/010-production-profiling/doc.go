// Package productionprofiling shows how to expose net/http/pprof safely and measures what a CPU profile costs.
// exposure.json (status codes of the four ways to serve pprof), admin-profile.json (what /debug/pprof/profile?seconds=2 returns)
// and overhead.json (the same CPU-bound work with and without a running CPU profile, 10 alternating rounds) are generated: run `go generate` in this folder.
// The ms numbers depend on the machine; the exposure statuses and the sampling rate do not.
package productionprofiling

//go:generate go test -run=^TestGenerate$ -count=1 . -args -generate
