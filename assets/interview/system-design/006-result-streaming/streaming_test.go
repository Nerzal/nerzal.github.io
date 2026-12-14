// Every number in exercise.json is computed here. If you change one, change both.
package resultstreaming_test

import (
	"os"
	"strings"
	"testing"
)

const (
	resultMegabytes   = 50_000
	memoryLimitMB     = 4_000
	linkMegabits      = 1_000
	bitsPerByte       = 8
	consumerMBPerSec  = 50
	blockMegabytes    = 8
	bufferBlocks      = 4
	cancelAfterSecond = 10
	compressionRatio  = 4 // assumption
)

func TestStreamingNumbers(t *testing.T) {
	linkMBPerSec := linkMegabits / bitsPerByte
	checks := []struct {
		name      string
		got, want int
	}{
		{"link MB/s", linkMBPerSec, 125},
		{"transfer s", resultMegabytes / linkMBPerSec, 400},
		{"consumer bound s", resultMegabytes / consumerMBPerSec, 1_000},
		{"memory over limit x10", resultMegabytes * 10 / memoryLimitMB, 125},
		{"stream memory MB", blockMegabytes * bufferBlocks, 32},
		{"compressed MB", resultMegabytes / compressionRatio, 12_500},
		{"compressed transfer s", resultMegabytes / compressionRatio / linkMBPerSec, 100},
		{"moved before cancel MB", cancelAfterSecond * linkMBPerSec, 1_250},
		{"wasted s", resultMegabytes/linkMBPerSec - cancelAfterSecond, 390},
		{"mistake: bytes", resultMegabytes / 1_000, 50},
		{"mistake: factor", resultMegabytes * bitsPerByte / (linkMegabits / bitsPerByte), 3_200},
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
		"125 MB/s", "400 s", "1,000 s", "1.000 s", "12.5 times", "12,5-Fache", "32 MB", "12.5 GB", "12,5 GB", "100 s", "1.25 GB", "1,25 GB", "3,200 s", "3.200 s", "50 s", "4 x 8 MB",
	} {
		if !strings.Contains(text, needle) {
			t.Errorf("exercise.json does not mention %q", needle)
		}
	}
}
