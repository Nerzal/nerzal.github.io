// Package investigation holds the data for a full performance investigation of problem.TopCustomers: symptom, CPU profile, allocation profile, three fixes and a repeated benchmark.
// cpu.pprof, allocs.pprof (from the same run of 2 s of TopCustomers), flame-cpu.json, alloc-space-top.json, alloc-objects-top.json, symptoms.json and bench.json are generated: run `go generate` in this folder.
// bench.json has ten runs per variant (ns/op, B/op, allocs/op), the order of the variants is what the exercise relies on; absolute numbers depend on the machine.
package investigation

//go:generate go test -trimpath -run=^TestGenerate$ -count=1 . -args -profiles=.
//go:generate go run ../../cmd/pprof2flame -in cpu.pprof -out flame-cpu.json -root problem.TopCustomers -levers fmt.Sprintf,sort.Slice -command "pprof.StartCPUProfile around 2 s of problem.TopCustomers(60,000 orders)"
//go:generate go run ../../cmd/pprof2flame -in allocs.pprof -out alloc-space-top.json -sample alloc_space -scale mb -root problem.TopCustomers -levers fmt.Sprintf,sort.Slice
//go:generate go run ../../cmd/pprof2flame -in allocs.pprof -out alloc-objects-top.json -sample alloc_objects -scale count -root problem.TopCustomers -levers fmt.Sprintf,sort.Slice

// Needs Graphviz (dot) on PATH for the SVG.
//go:generate go run ../../cmd/pprofsvg -out cpu.svg -- -nodecount=40 -focus=TopCustomers cpu.pprof
