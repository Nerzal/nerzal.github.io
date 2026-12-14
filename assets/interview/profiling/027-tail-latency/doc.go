// Package taillatency measures a request handler whose p99 and p99.9 have different causes.
// For every variant (baseline, noheavy, nolock, neither) go generate writes run-<variant>.json: three runs with mean, percentiles and a tail decomposition
// (which requests at or above the p99 / p99.9 took the expensive path or waited for the lock). histogram-baseline.json is the latency histogram of the third baseline run.
// cpu-baseline.pprof and mutex-baseline.pprof are the profiles of that run; the *-top.json tables and flame-cpu.json are derived with pprof2flame.
// The harness is closed-loop (3 workers, each sends the next request when the previous one finished), GOMAXPROCS is fixed to 4. Latencies are in microseconds.
// Absolute values depend on the machine; which source sets which percentile is what the exercise relies on.
package taillatency

//go:generate go test -trimpath -run=^TestGenerate$ -count=1 . -args -profiles=. -variant=baseline
//go:generate go test -trimpath -run=^TestGenerate$ -count=1 . -args -profiles=. -variant=noheavy
//go:generate go test -trimpath -run=^TestGenerate$ -count=1 . -args -profiles=. -variant=nolock
//go:generate go test -trimpath -run=^TestGenerate$ -count=1 . -args -profiles=. -variant=neither
//go:generate go run ../../cmd/pprof2flame -in cpu-baseline.pprof -out flame-cpu.json -root taillatency_test.worker -levers problem.(*Service).Handle -command "pprof.StartCPUProfile around 3 workers x 40,000 requests, GOMAXPROCS 4"
//go:generate go run ../../cmd/pprof2flame -in mutex-baseline.pprof -out mutex-top.json -sample delay -scale ms -levers problem.(*Service).Handle,problem.(*Service).Maintain
