// Package lockconvoy holds a checksum store whose lock is held for the whole 4 KiB SHA-256, plus two fixes.
// For every variant (locked, outside, sharded) go generate writes cpu-<variant>.pprof, mutex-<variant>.pprof and run-<variant>.json
// (three runs each with uniform keys and with a single hot key: wall time); the profiles come from the third uniform run. The run-*.json numbers depend on the machine; GOMAXPROCS is fixed to 8 in the generating test.
// *-top.json tables and flame-locked.json are derived with pprof2flame.
package lockconvoy

//go:generate go test -trimpath -run=^TestGenerate$ -count=1 . -args -profiles=. -variant=locked
//go:generate go test -trimpath -run=^TestGenerate$ -count=1 . -args -profiles=. -variant=outside
//go:generate go test -trimpath -run=^TestGenerate$ -count=1 . -args -profiles=. -variant=sharded
//go:generate go run ../../cmd/pprof2flame -in cpu-locked.pprof -out flame-locked.json -root lockconvoy_test.worker -levers "problem.(*Store).PutLocked" -command "pprof.StartCPUProfile around 16 goroutines x 20,000 PutLocked of 4 KiB"
//go:generate go run ../../cmd/pprof2flame -in cpu-outside.pprof -out flame-outside.json -root lockconvoy_test.worker -levers "problem.(*Store).PutOutside"
//go:generate go run ../../cmd/pprof2flame -in mutex-locked.pprof -out mutex-locked-top.json -sample delay -scale ms -levers "problem.(*Store).PutLocked"
//go:generate go run ../../cmd/pprof2flame -in mutex-outside.pprof -out mutex-outside-top.json -sample delay -scale ms -levers "problem.(*Store).PutOutside"
//go:generate go run ../../cmd/pprof2flame -in mutex-sharded.pprof -out mutex-sharded-top.json -sample delay -scale ms -levers "problem.(*ShardedStore).PutLocked"
