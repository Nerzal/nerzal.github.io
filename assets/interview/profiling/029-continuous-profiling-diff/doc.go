// Package profilediff holds 8 CPU profiles of a pipeline before a deploy and 8 after it (before-<n>.pprof, after-<n>.pprof), each from a run with a different request count (after the deploy the service also carries 25% more traffic), as a continuous-profiling system would collect at varying load.
// The deploy added problem.Validate: 5 more rounds on top of 35 per request, a true increase of 14.3% in work.
// analysis.json holds per-profile numbers and exact Mann-Whitney p-values; before-merged.pprof / after-merged.pprof are the merged profiles; diff-raw.txt, diff-normalized.txt and diff-per-request.json are the comparisons.
// Run `go generate` in this folder. By hand: go tool pprof -top -cum -diff_base=before-merged.pprof after-merged.pprof (add -normalize for the normalised view).
package profilediff

//go:generate go test -trimpath -run=^TestGenerate$ -count=1 . -args -profiles=.
