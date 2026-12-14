// Package gocloakallocreadall holds a real heap profile of GetUsers(max=1000) against an in-process Keycloak stub: about 470 KB of JSON per response, resty's default body reading.
// mem.pprof is copied from the gocloak repository (benchmarks/profiles/20261121-110531/getusers1000/old) and was recorded with Go 1.26.2; it is not regenerated here.
// flame.json (alloc_space, MB) and mem.svg are generated: run `go generate` in this folder. Needs Graphviz (dot) on PATH for the SVG.
// By hand: go tool pprof -sample_index=alloc_space -top -cum mem.pprof
package gocloakallocreadall

//go:generate go run ../../cmd/pprof2flame -in mem.pprof -out flame.json -sample alloc_space -flame -scale mb -root github.com/Nerzal/gocloak/v15.(*GoCloak).GetUsers -levers "github.com/go-resty/resty/v2.readAllWithLimit" -command "go test -bench=OfflineHTTP/endpoint=users1000/client=gocloak -memprofile=mem.pprof"
//go:generate go run ../../cmd/pprofsvg -out mem.svg -- -sample_index=alloc_space -nodecount=30 -focus=GetUsers mem.pprof
