package syscallheavy_test

import (
	"encoding/json"
	"flag"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"runtime/pprof"
	"testing"
	"time"

	"nerzal.github.io/interview/profiling/021-syscall-heavy/problem"
)

const records = 2_000_000

var profilesDirectory = flag.String("profiles", "", "write profiles and syscalls.json into this directory (used by go generate)")

// countingFile counts the Write and Read calls that reach the operating system.
type countingFile struct {
	file   *os.File
	writes int
	reads  int
}

func (c *countingFile) Write(data []byte) (int, error) { c.writes++; return c.file.Write(data) }
func (c *countingFile) Read(data []byte) (int, error)  { c.reads++; return c.file.Read(data) }

func TestVariantsAgree(t *testing.T) {
	for _, write := range []func(io.Writer, int) error{problem.WriteRecords, problem.WriteRecordsBuffered} {
		path := filepath.Join(t.TempDir(), "log")
		file, err := os.Create(path)
		if err != nil {
			t.Fatal(err)
		}
		if err := write(file, 1000); err != nil {
			t.Fatal(err)
		}
		file.Close()
		reader, _ := os.Open(path)
		defer reader.Close()
		for _, count := range []func(io.Reader) (int, error){problem.CountRecords, problem.CountRecordsBuffered} {
			reader.Seek(0, io.SeekStart)
			if got, err := count(reader); err != nil || got != 1000 {
				t.Fatalf("got %d records, %v", got, err)
			}
		}
	}
}

func BenchmarkWrite(b *testing.B) {
	for name, write := range map[string]func(io.Writer, int) error{"unbuffered": problem.WriteRecords, "buffered": problem.WriteRecordsBuffered} {
		b.Run(name, func(b *testing.B) {
			file, err := os.Create(filepath.Join(b.TempDir(), "log"))
			if err != nil {
				b.Fatal(err)
			}
			defer file.Close()
			for b.Loop() {
				if err := write(file, 100_000); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}

func TestGenerate(t *testing.T) {
	if *profilesDirectory == "" {
		t.Skip("run with -profiles=<dir> (go generate does)")
	}
	dir := t.TempDir()
	result := map[string]any{"goos": runtime.GOOS, "records": records, "recordBytes": 32}
	for _, variant := range []struct {
		name  string
		write func(io.Writer, int) error
		count func(io.Reader) (int, error)
	}{{"unbuffered", problem.WriteRecords, problem.CountRecords}, {"buffered", problem.WriteRecordsBuffered, problem.CountRecordsBuffered}} {
		path := filepath.Join(dir, variant.name)
		var writeMillis []float64
		var writeCalls, readCalls int
		for run := range 3 {
			file, err := os.Create(path)
			if err != nil {
				t.Fatal(err)
			}
			counted := &countingFile{file: file}
			profileFile, _ := os.Create(filepath.Join(*profilesDirectory, "cpu-"+variant.name+".pprof"))
			if run == 2 { // the profile comes from the last run only
				pprof.StartCPUProfile(profileFile)
			}
			start := time.Now()
			if err := variant.write(counted, records); err != nil {
				t.Fatal(err)
			}
			writeMillis = append(writeMillis, float64(time.Since(start).Microseconds())/1000)
			if run == 2 {
				pprof.StopCPUProfile()
			}
			profileFile.Close()
			writeCalls = counted.writes
			file.Close()
		}
		var readMillis []float64
		for range 3 {
			file, _ := os.Open(path)
			counted := &countingFile{file: file}
			start := time.Now()
			total, err := variant.count(counted)
			if err != nil || total != records {
				t.Fatalf("read %d records: %v", total, err)
			}
			readMillis = append(readMillis, float64(time.Since(start).Microseconds())/1000)
			readCalls = counted.reads
			file.Close()
		}
		result[variant.name] = map[string]any{"writeCalls": writeCalls, "writeMillis": writeMillis, "readCalls": readCalls, "readMillis": readMillis}
	}
	encoded, _ := json.MarshalIndent(result, "", "  ")
	if err := os.WriteFile(filepath.Join(*profilesDirectory, "syscalls.json"), append(encoded, '\n'), 0o644); err != nil {
		t.Fatal(err)
	}
}
