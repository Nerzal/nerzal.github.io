// Package heapinuseleak holds a session cache that never evicts, and a bounded variant.
// The *.pprof, flame.json and *-top.json files are generated: run `go generate` in this folder.
// -memprofilerate=1 records every allocation, so the byte counts do not depend on sampling.
// `go test -memprofile` leaves a *.test.exe (*.test on Linux/macOS) behind; delete it, it is not part of the exercise.
package heapinuseleak

//go:generate go test -run=^TestServeRequestsEarly$ -memprofile=mem-early.pprof -memprofilerate=1 .
//go:generate go test -run=^TestServeRequests$ -memprofile=mem.pprof -memprofilerate=1 .
//go:generate go test -run=^TestServeRequestsBounded$ -memprofile=mem-bounded.pprof -memprofilerate=1 .
//go:generate go run ../../cmd/pprof2flame -in mem.pprof -out flame.json -sample inuse_space -flame -scale mb -root problem.HandleRequest -levers problem.loadHistory,problem.loadPreferences,problem.loadTemplates -command "go test -run=^TestServeRequests$ -memprofile=mem.pprof -memprofilerate=1"
//go:generate go run ../../cmd/pprof2flame -in mem-early.pprof -out inuse-space-early-top.json -sample inuse_space -scale mb -root problem.HandleRequest
//go:generate go run ../../cmd/pprof2flame -in mem.pprof -out inuse-space-top.json -sample inuse_space -scale mb -root problem.HandleRequest
//go:generate go run ../../cmd/pprof2flame -in mem.pprof -out alloc-space-top.json -sample alloc_space -scale mb -root problem.HandleRequest
//go:generate go run ../../cmd/pprof2flame -in mem-bounded.pprof -out inuse-space-bounded-top.json -sample inuse_space -scale mb -root problem.HandleRequestBounded

// Needs Graphviz (dot) on PATH for the SVG.
//go:generate go run ../../cmd/pprofsvg -out mem.svg -- -sample_index=inuse_space -nodecount=40 -focus=HandleRequest mem.pprof
