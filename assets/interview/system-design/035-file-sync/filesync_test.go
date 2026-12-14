// Every number in exercise.json is computed here. If you change one, change both.
package filesync_test

import (
	"os"
	"strings"
	"testing"
)

const (
	fileMiB     = 1_024
	chunkMiB    = 4
	hashBytes   = 32
	bytesPerKiB = 1_024
)

func TestFileSyncNumbers(t *testing.T) {
	chunks := fileMiB / chunkMiB
	checks := []struct {
		name      string
		got, want int
	}{
		{"chunks per 1 GiB file", chunks, 256},
		{"manifest KiB", chunks * hashBytes / bytesPerKiB, 8},
		{"re-upload MiB after fixed-chunk insert", chunks * chunkMiB, 1_024},
	}
	for _, check := range checks {
		if check.got != check.want {
			t.Errorf("%s = %d, want %d", check.name, check.got, check.want)
		}
	}
}

func TestExerciseTextMatchesNumbers(t *testing.T) {
	raw, err := os.ReadFile("exercise.json")
	if err != nil {
		t.Fatal(err)
	}
	text := string(raw)
	for _, needle := range []string{
		"256 chunks", "256 Chunks", "1,024 MiB / 4 MiB = 256", "1.024 MiB / 4 MiB = 256", "256 hashes x 32 bytes = 8 KiB", "256 Hashes x 32 Byte = 8 KiB",
	} {
		if !strings.Contains(text, needle) {
			t.Errorf("exercise.json does not mention %q", needle)
		}
	}
}
