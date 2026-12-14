// Package schedulerlatency holds an interactive request path that shares four processors with a batch job, started as a goroutine storm or bounded.
// For every variant (idle, unbounded, workers4, workers2) go generate writes run-<variant>.json (three runs). The CPU profile cpu-unbounded.pprof and the trace-derived sched.pprof come from the third unbounded run.
// Requests arrive every millisecond on a ticker; latency is measured from the intended arrival time, so a late tick counts as latency (no coordinated omission).
// GOMAXPROCS is fixed to 4. Latencies are in microseconds; absolute values depend on the machine, the order of the variants does not.
// To look at the trace yourself: go test -run='^TestGenerate$' . -args -profiles=. -variant=unbounded -keeptrace, then go tool trace trace.out
package schedulerlatency

//go:generate go test -trimpath -run=^TestGenerate$ -count=1 . -args -profiles=. -variant=idle
//go:generate go test -trimpath -run=^TestGenerate$ -count=1 . -args -profiles=. -variant=unbounded
//go:generate go test -trimpath -run=^TestGenerate$ -count=1 . -args -profiles=. -variant=workers4
//go:generate go test -trimpath -run=^TestGenerate$ -count=1 . -args -profiles=. -variant=workers2
//go:generate go run ../../cmd/pprof2flame -in cpu-unbounded.pprof -out flame-cpu.json -command "pprof.StartCPUProfile around problem.BatchUnbounded(4000) plus 1,500 requests, GOMAXPROCS 4"
//go:generate go run ../../cmd/pprof2flame -in sched.pprof -out sched-top.json -sample delay -scale ms -levers problem.BatchUnbounded.func1,problem.Crunch,problem.HandleRequest
//go:generate go run ../../cmd/pprof2flame -in sched.pprof -out flame-sched.json -sample delay -scale ms -flame -levers problem.BatchUnbounded.func1,problem.Crunch -command "go tool trace -pprof=sched trace.out"

// Needs Graphviz (dot) on PATH for the SVG.
//go:generate go run ../../cmd/pprofsvg -out sched.svg -- -nodecount=40 sched.pprof
