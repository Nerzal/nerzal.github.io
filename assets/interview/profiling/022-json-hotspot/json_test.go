package jsonhotspot_test

import (
	"bytes"
	"encoding/json"
	"flag"
	"os"
	"path/filepath"
	"runtime"
	"runtime/pprof"
	"testing"

	"nerzal.github.io/interview/profiling/022-json-hotspot/problem"
)

var profilesDirectory = flag.String("profiles", "", "write cpu.pprof and bench.json into this directory (used by go generate)")

var events = problem.NewEvents(1000)

func TestEncodersAgree(t *testing.T) {
	fromMaps, err := problem.EncodeMaps(events)
	if err != nil {
		t.Fatal(err)
	}
	fromStructs, _ := problem.EncodeStructs(events)
	var buffer bytes.Buffer
	if err := problem.EncodeReused(&buffer, events); err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(fromMaps, fromStructs) || !bytes.Equal(fromMaps, buffer.Bytes()) {
		t.Fatal("encoders produce different bytes")
	}
}

func BenchmarkMaps(b *testing.B) {
	b.ReportAllocs()
	for b.Loop() {
		problem.EncodeMaps(events)
	}
}

func BenchmarkStructs(b *testing.B) {
	b.ReportAllocs()
	for b.Loop() {
		problem.EncodeStructs(events)
	}
}

func BenchmarkReused(b *testing.B) {
	b.ReportAllocs()
	var buffer bytes.Buffer
	for b.Loop() {
		problem.EncodeReused(&buffer, events)
	}
}

func TestGenerate(t *testing.T) {
	if *profilesDirectory == "" {
		t.Skip("run with -profiles=<dir> (go generate does)")
	}
	file, err := os.Create(filepath.Join(*profilesDirectory, "cpu.pprof"))
	if err != nil {
		t.Fatal(err)
	}
	pprof.StartCPUProfile(file)
	for range 2000 {
		problem.EncodeMaps(events)
	}
	pprof.StopCPUProfile()
	file.Close()

	type result struct {
		NsPerOp     []int64 `json:"nsPerOp"`
		BytesPerOp  int64   `json:"bytesPerOp"`
		AllocsPerOp int64   `json:"allocsPerOp"`
	}
	results := map[string]any{"events": len(events), "gomaxprocs": runtime.GOMAXPROCS(0)}
	for name, benchmark := range map[string]func(*testing.B){"maps": BenchmarkMaps, "structs": BenchmarkStructs, "reused": BenchmarkReused} {
		var current result
		for range 3 {
			measured := testing.Benchmark(benchmark)
			current.NsPerOp = append(current.NsPerOp, measured.NsPerOp())
			current.BytesPerOp, current.AllocsPerOp = measured.AllocedBytesPerOp(), measured.AllocsPerOp()
		}
		results[name] = current
	}
	encoded, _ := json.MarshalIndent(results, "", "  ")
	if err := os.WriteFile(filepath.Join(*profilesDirectory, "bench.json"), append(encoded, '\n'), 0o644); err != nil {
		t.Fatal(err)
	}
}
