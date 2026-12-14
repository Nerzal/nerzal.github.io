// Package jsonhotspot holds an event encoder whose CPU profile is dominated by encoding/json and reflection.
// cpu.pprof, flame.json and bench.json are generated: run `go generate` in this folder.
// bench.json has three runs per variant; ns/op depends on the machine, the order of the variants is what the exercise relies on.
package jsonhotspot

//go:generate go test -trimpath -run=^TestGenerate$ -count=1 . -args -profiles=.
//go:generate go run ../../cmd/pprof2flame -in cpu.pprof -out flame.json -root problem.EncodeMaps -levers encoding/json.Marshal -command "pprof.StartCPUProfile around 2,000 x problem.EncodeMaps(1000 events)"

// Needs Graphviz (dot) on PATH for the SVG.
//go:generate go run ../../cmd/pprofsvg -out cpu.svg -- -nodecount=40 -focus=EncodeMaps cpu.pprof
