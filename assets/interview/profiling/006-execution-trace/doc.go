// Package executiontrace holds a request fan-out that is slow in ways a CPU profile cannot show: scheduler queueing and GC.
// The *.pprof files, metrics-*.json and the *-top.json tables are generated: run `go generate` in this folder.
// trace.out is the execution trace of the last unbounded run (runtime/trace.Start around problem.Serve); open it with: go tool trace trace.out
// To record your own: go test -run='^$' -bench='^BenchmarkServe$' -benchtime=1x -trace=trace.out
// sched.pprof, sync.pprof and syscall.pprof come from `go tool trace -pprof=sched|sync|syscall trace.out`.
// GOMAXPROCS is fixed to 4 in the generating test so that the queueing does not depend on the machine's core count.
// Three runs per variant (metrics-<variant>-<n>.json) show how much the numbers move; the profiles and the trace come from the last unbounded run.
// Latency percentiles are upper bounds of runtime/metrics histogram buckets; absolute numbers change between runs, the order of the two variants does not.
package executiontrace

//go:generate go test -trimpath -run=^TestGenerate$ -count=1 . -args -profiles=. -variant=unbounded -run=1
//go:generate go test -trimpath -run=^TestGenerate$ -count=1 . -args -profiles=. -variant=unbounded -run=2
//go:generate go test -trimpath -run=^TestGenerate$ -count=1 . -args -profiles=. -variant=unbounded -run=3
//go:generate go test -trimpath -run=^TestGenerate$ -count=1 . -args -profiles=. -variant=bounded -run=1
//go:generate go test -trimpath -run=^TestGenerate$ -count=1 . -args -profiles=. -variant=bounded -run=2
//go:generate go test -trimpath -run=^TestGenerate$ -count=1 . -args -profiles=. -variant=bounded -run=3
//go:generate go run ../../cmd/pprof2flame -in sched.pprof -out sched-top.json -sample delay -scale ms -levers problem.Serve.func1,problem.handle,runtime.gcAssistAlloc,runtime.makeslice
//go:generate go run ../../cmd/pprof2flame -in sync.pprof -out sync-top.json -sample delay -scale ms -levers "problem.(*Cache).record,os.(*File).WriteString"
//go:generate go run ../../cmd/pprof2flame -in syscall.pprof -out syscall-top.json -sample delay -scale ms
