// Package gocloaktlshandshakes holds a real CPU profile of the old gocloak connection pool: 16 concurrent GetUserByID calls over TLS/HTTP1.1 against an in-process server, with resty's default idle connection limit (GOMAXPROCS+1).
// cpu.pprof is copied from the gocloak repository (benchmarks/profiles/20261121-110531/pool-tls-h1/old). It was recorded with Go 1.26.2 on Windows (CPU=4, BENCHTIME=5s); the profile is not regenerated here. flame.json and cpu.svg are generated: run `go generate` in this folder.
// Needs Graphviz (dot) on PATH for the SVG. By hand: go tool pprof -http=:8080 cpu.pprof
package gocloaktlshandshakes

//go:generate go run ../../cmd/pprof2flame -in cpu.pprof -out flame.json -max-frames 60 -levers "net/http.(*Transport).dialConn,net/http.(*Transport).getConn,net/http.(*Transport).dialConnFor" -command "go test -bench=OfflinePool/proto=tls-h1 -benchtime=5s -cpu=4 -cpuprofile=cpu.pprof"
//go:generate go run ../../cmd/pprofsvg -out cpu.svg -- -nodecount=45 -focus=Handshake|dialConn cpu.pprof
