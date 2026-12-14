// Every number in exercise.json is computed here. If you change one, change both.
package videostreaming_test

import (
	"os"
	"strings"
	"testing"
)

const (
	viewers          = 1_000_000
	viewerMbps       = 3
	hitPercent       = 95
	edgePortGbps     = 40
	videoSeconds     = 600
	segmentSeconds   = 4
	renditions       = 4
	uploadsPerDay    = 100_000
	megabitsPerGbps  = 1_000
	megabytesPerTB   = 1_000_000
	ladderKilobitsPS = 5_000 + 3_000 + 1_500 + 500
)

func TestStreamingNumbers(t *testing.T) {
	egressGbps := viewers * viewerMbps / megabitsPerGbps
	videoMegabytes := ladderKilobitsPS * videoSeconds / 1_000 / 8
	checks := []struct {
		name      string
		got, want int
	}{
		{"egress Gbps", egressGbps, 3_000},
		{"origin Gbps", egressGbps * (100 - hitPercent) / 100, 150},
		{"viewers per edge server, rounded to thousands", (edgePortGbps*megabitsPerGbps/viewerMbps + 500) / 1_000 * 1_000, 13_000},
		{"segments per rendition", videoSeconds / segmentSeconds, 150},
		{"segments per video", videoSeconds / segmentSeconds * renditions, 600},
		{"ladder Mbps", ladderKilobitsPS / 1_000, 10},
		{"megabytes per video", videoMegabytes, 750},
		{"terabytes per day", uploadsPerDay * videoMegabytes / megabytesPerTB, 75},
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
		"3 Tbps", "3 Tbit/s", "3,000 Gbps", "3.000 Gbit/s", "150 Gbps", "150 Gbit/s", "13,000", "13.000",
		"150 chunks", "150 Chunks", "600 per video", "600 pro Video", "10 x 600 / 8 = 750 MB", "75 TB",
	} {
		if !strings.Contains(text, needle) {
			t.Errorf("exercise.json does not mention %q", needle)
		}
	}
}
