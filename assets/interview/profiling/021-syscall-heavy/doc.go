// Package syscallheavy holds a log writer and reader that issue one system call per 32-byte record, plus the buffered fix.
// cpu-unbuffered.pprof, cpu-buffered.pprof, flame.json, top-buffered.json and syscalls.json are generated: run `go generate` in this folder.
// The profiles are recorded on the machine named in syscalls.json ("goos"); the syscall frame names differ between Windows (syscall.WriteFile) and Linux (syscall.write).
// `go test -cpuprofile` leaves a *.test.exe behind; this folder avoids it by profiling inside the test with runtime/pprof.
package syscallheavy

//go:generate go test -trimpath -run=^TestGenerate$ -count=1 . -args -profiles=.
//go:generate go run ../../cmd/pprof2flame -in cpu-unbuffered.pprof -out flame.json -root problem.WriteRecords -command "pprof.StartCPUProfile around problem.WriteRecords(file, 2000000)"
//go:generate go run ../../cmd/pprof2flame -in cpu-buffered.pprof -out top-buffered.json -root problem.WriteRecordsBuffered
