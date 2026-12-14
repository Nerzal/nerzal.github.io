// Package gocloakjsoncheckvalid holds two real CPU profiles of decoding 1000 Keycloak users with encoding/json.Unmarshal into []*gocloak.User (about 470 KB of JSON).
// cpu-old.pprof is the v1 engine, cpu-new.pprof the v2 engine behind the same encoding/json API. Both are copied from the gocloak repository (benchmarks/profiles/20261121-110531/json-users1000/{old,new}) and were recorded with Go 1.26.2, not regenerated here.
// flame.json and cpu.svg come from cpu-old.pprof: run `go generate` in this folder. Needs Graphviz (dot) on PATH for the SVG.
// By hand: go tool pprof -top -cum cpu-old.pprof, then the same for cpu-new.pprof, and compare the encoding/json.checkValid line.
package gocloakjsoncheckvalid

//go:generate go run ../../cmd/pprof2flame -in cpu-old.pprof -out flame.json -max-frames 40 -levers "encoding/json.checkValid,encoding/json.(*decodeState).unmarshal" -command "go test -bench=JSONUnmarshal/payload=users1000/api=v1 -cpuprofile=cpu-old.pprof"
//go:generate go run ../../cmd/pprofsvg -out cpu.svg -- -nodecount=35 -focus=json.Unmarshal cpu-old.pprof
