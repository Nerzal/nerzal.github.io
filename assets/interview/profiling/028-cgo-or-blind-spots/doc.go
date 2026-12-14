// Package blindspots holds two small experiments about what pprof does not show.
// downstream: 8 callers x 100 calls, each doing ~20 us of hashing and then waiting 2 ms for a reply. cpu-downstream.pprof, block-downstream.pprof (SetBlockProfileRate(1)) and a run with the default rate.
// child: a parent process that waits for a child process burning CPU. cpu-child.pprof is the parent's profile; the child's CPU time comes from os.ProcessState.
// experiments.json holds the wall times, profile sample counts and CPU times (three runs). Run `go generate` in this folder.
// The child is the test binary itself, re-run with BLINDSPOTS_CHILD set, so no other program is needed.
package blindspots

//go:generate go test -trimpath -run=^TestGenerate$ -count=1 . -args -profiles=.
//go:generate go run ../../cmd/pprof2flame -in cpu-downstream.pprof -out flame-downstream.json -command "pprof.StartCPUProfile around problem.CallDownstream(8, 100, 2ms)"
//go:generate go run ../../cmd/pprof2flame -in cpu-child.pprof -out flame-child.json -command "pprof.StartCPUProfile around exec.Command(test binary).Run()"
//go:generate go run ../../cmd/pprof2flame -in block-downstream.pprof -out block-downstream-top.json -sample delay -scale ms
