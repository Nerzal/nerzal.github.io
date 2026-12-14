package profilediff_test

import (
	"encoding/json"
	"flag"
	"fmt"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"runtime/pprof"
	"slices"
	"strings"
	"testing"

	"github.com/google/pprof/profile"

	"nerzal.github.io/interview/profiling/029-continuous-profiling-diff/problem"
)

const runs = 8

var profilesDirectory = flag.String("profiles", "", "write profiles and analysis.json into this directory (used by go generate)")

func TestValidationOnlyAddsWork(t *testing.T) {
	without, with := problem.Serve(1, false), problem.Serve(1, true)
	if without^with != problem.Validate(0) {
		t.Fatal("the validated build must differ from the old one by exactly the Validate stage")
	}
}

// requestCount varies from run to run, like the load on a service. After the deploy the service also carries 25% more traffic.
func requestCount(run int, side string) int {
	count := 15_000 + (run*7919)%15_000
	if side == "after" {
		return count * 5 / 4
	}
	return count
}

type profileStats struct {
	Side                     string  `json:"side"`
	Run                      int     `json:"run"`
	Requests                 int     `json:"requests"`
	SampleSeconds            float64 `json:"sampleSeconds"`
	ValidateSeconds          float64 `json:"validateSeconds"`
	MicrosecondsPerRequest   float64 `json:"microsecondsPerRequest"`
	ValidateMicrosPerRequest float64 `json:"validateMicrosecondsPerRequest"`
	ParseMicros              float64 `json:"parseMicrosecondsPerRequest"`
	HandleMicros             float64 `json:"handleMicrosecondsPerRequest"`
	EncodeMicros             float64 `json:"encodeMicrosecondsPerRequest"`
}

func recordProfile(t *testing.T, name string, work func()) *profile.Profile {
	t.Helper()
	path := filepath.Join(*profilesDirectory, name)
	file, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	pprof.StartCPUProfile(file)
	work()
	pprof.StopCPUProfile()
	file.Close()
	raw, _ := os.Open(path)
	defer raw.Close()
	parsed, err := profile.Parse(raw)
	if err != nil {
		t.Fatal(err)
	}
	return parsed
}

// secondsWhere sums the CPU time of samples whose stack contains the function (cumulative) or all samples when name is empty.
func secondsWhere(parsed *profile.Profile, name string) float64 {
	var nanoseconds int64
	for _, sample := range parsed.Sample {
		if name == "" || stackContains(sample, name) {
			nanoseconds += sample.Value[1]
		}
	}
	return float64(nanoseconds) / 1e9
}

func stackContains(sample *profile.Sample, name string) bool {
	for _, location := range sample.Location {
		for _, line := range location.Line {
			if line.Function.Name == name {
				return true
			}
		}
	}
	return false
}

func TestGenerate(t *testing.T) {
	if *profilesDirectory == "" {
		t.Skip("run with -profiles=<dir> (go generate does)")
	}
	var stats []profileStats
	parsed := map[string][]*profile.Profile{}
	for run := 1; run <= runs; run++ {
		for _, side := range []string{"before", "after"} {
			count := requestCount(run, side)
			current := recordProfile(t, fmt.Sprintf("%s-%d.pprof", side, run), func() { problem.Serve(count, side == "after") })
			parsed[side] = append(parsed[side], current)
			const prefix = "nerzal.github.io/interview/profiling/029-continuous-profiling-diff/problem."
			perRequest := func(seconds float64) float64 { return round(seconds * 1e6 / float64(count)) }
			total := secondsWhere(current, "")
			stats = append(stats, profileStats{side, run, count, round(total), round(secondsWhere(current, prefix+"Validate")), perRequest(total), perRequest(secondsWhere(current, prefix+"Validate")),
				perRequest(secondsWhere(current, prefix+"Parse")), perRequest(secondsWhere(current, prefix+"Handle")), perRequest(secondsWhere(current, prefix+"Encode"))})
		}
	}
	mergedProfiles := map[string]*profile.Profile{}
	for _, side := range []string{"before", "after"} {
		merged, err := profile.Merge(parsed[side])
		if err != nil {
			t.Fatal(err)
		}
		mergedProfiles[side] = merged
		file, _ := os.Create(filepath.Join(*profilesDirectory, side+"-merged.pprof"))
		merged.Write(file)
		file.Close()
	}
	for name, arguments := range map[string][]string{"diff-raw.txt": {}, "diff-normalized.txt": {"-normalize"}} {
		command := exec.Command("go", append([]string{"tool", "pprof", "-top", "-cum", "-nodecount=12", "-focus=problem\\.(Parse|Validate|Handle|Encode)$", "-diff_base=before-merged.pprof"}, append(arguments, "after-merged.pprof")...)...)
		command.Dir = *profilesDirectory
		output, err := command.CombinedOutput()
		if err != nil {
			t.Fatalf("pprof: %v\n%s", err, output)
		}
		os.WriteFile(filepath.Join(*profilesDirectory, name), withoutMachineHeader(output), 0o644)
	}
	writePerRequest(t, stats, mergedProfiles)
	perRun := func(side string, pick func(profileStats) float64) []float64 {
		var values []float64
		for _, current := range stats {
			if current.Side == side {
				values = append(values, pick(current))
			}
		}
		return values
	}
	total := func(s profileStats) float64 { return s.MicrosecondsPerRequest }
	validate := func(s profileStats) float64 { return s.ValidateMicrosPerRequest }
	before, after := perRun("before", total), perRun("after", total)
	beforeFirstHalf, beforeSecondHalf := before[:runs/2], before[runs/2:]
	result := map[string]any{
		"profiles": stats, "trueExtraWorkPercent": round(5.0 / 35 * 100),
		"beforeMicrosPerRequestMean": round(mean(before)), "afterMicrosPerRequestMean": round(mean(after)),
		"validateAfterMicrosPerRequestMean":   round(mean(perRun("after", validate))),
		"mannWhitneyPBeforeVsAfter":           round(mannWhitneyP(before, after)),
		"mannWhitneyPParse":                   round(mannWhitneyP(perRun("before", func(s profileStats) float64 { return s.ParseMicros }), perRun("after", func(s profileStats) float64 { return s.ParseMicros }))),
		"mannWhitneyPHandle":                  round(mannWhitneyP(perRun("before", func(s profileStats) float64 { return s.HandleMicros }), perRun("after", func(s profileStats) float64 { return s.HandleMicros }))),
		"mannWhitneyPEncode":                  round(mannWhitneyP(perRun("before", func(s profileStats) float64 { return s.EncodeMicros }), perRun("after", func(s profileStats) float64 { return s.EncodeMicros }))),
		"mannWhitneyPBeforeVsAfterThreeRuns":  round(mannWhitneyP(before[:3], after[:3])),
		"mannWhitneyPAAFirstHalfVsSecondHalf": round(mannWhitneyP(beforeFirstHalf, beforeSecondHalf)),
		"minimumPTwoSidedThreeVsThree":        round(2.0 / 20), "minimumPTwoSidedFourVsFour": round(2.0 / 70),
	}
	encoded, _ := json.MarshalIndent(result, "", "  ")
	if err := os.WriteFile(filepath.Join(*profilesDirectory, "analysis.json"), append(encoded, '\n'), 0o644); err != nil {
		t.Fatal(err)
	}
}

func round(value float64) float64 { return math.Round(value*100000) / 100000 }

func mean(values []float64) float64 {
	var sum float64
	for _, value := range values {
		sum += value
	}
	return sum / float64(len(values))
}

// mannWhitneyP is the exact two-sided p-value of the rank-sum test, found by enumerating every split of the pooled ranks.
func mannWhitneyP(first, second []float64) float64 {
	pooled := append(slices.Clone(first), second...)
	ranks := make([]float64, len(pooled))
	for index, value := range pooled {
		for _, other := range pooled {
			switch {
			case other < value:
				ranks[index]++
			case other == value:
				ranks[index] += 0.5
			}
		}
		ranks[index] += 0.5
	}
	observed := rankSum(ranks, len(first))
	expected := float64(len(first)) * (float64(len(pooled)) + 1) / 2
	var extreme, total int
	choose(len(pooled), len(first), func(chosen []int) {
		var sum float64
		for _, index := range chosen {
			sum += ranks[index]
		}
		total++
		if math.Abs(sum-expected) >= math.Abs(observed-expected)-1e-9 {
			extreme++
		}
	})
	return float64(extreme) / float64(total)
}

func rankSum(ranks []float64, firstCount int) float64 {
	var sum float64
	for _, rank := range ranks[:firstCount] {
		sum += rank
	}
	return sum
}

func choose(total, pick int, visit func([]int)) {
	chosen := make([]int, 0, pick)
	var walk func(start int)
	walk = func(start int) {
		if len(chosen) == pick {
			visit(chosen)
			return
		}
		for index := start; index < total; index++ {
			chosen = append(chosen, index)
			walk(index + 1)
			chosen = chosen[:len(chosen)-1]
		}
	}
	walk(0)
}

// withoutMachineHeader drops the File and Build ID lines, which carry a local path.
func withoutMachineHeader(output []byte) []byte {
	var kept []string
	for _, line := range strings.Split(string(output), "\n") {
		if !strings.HasPrefix(line, "File:") && !strings.HasPrefix(line, "Build ID:") {
			kept = append(kept, line)
		}
	}
	return []byte(strings.Join(kept, "\n"))
}

// writePerRequest divides each stage's cumulative CPU time by the number of requests behind the merged profile: the comparison that survives a change in load.
func writePerRequest(t *testing.T, stats []profileStats, merged map[string]*profile.Profile) {
	t.Helper()
	requests := map[string]int{}
	for _, current := range stats {
		requests[current.Side] += current.Requests
	}
	type row struct {
		Function string  `json:"function"`
		Before   float64 `json:"beforeMicrosecondsPerRequest"`
		After    float64 `json:"afterMicrosecondsPerRequest"`
		Delta    float64 `json:"deltaMicrosecondsPerRequest"`
	}
	const prefix = "nerzal.github.io/interview/profiling/029-continuous-profiling-diff/problem."
	var rows []row
	for _, stage := range []string{"Parse", "Validate", "Handle", "Encode"} {
		before := secondsWhere(merged["before"], prefix+stage) * 1e6 / float64(requests["before"])
		after := secondsWhere(merged["after"], prefix+stage) * 1e6 / float64(requests["after"])
		rows = append(rows, row{stage, round(before), round(after), round(after - before)})
	}
	encoded, _ := json.MarshalIndent(map[string]any{"requestsBefore": requests["before"], "requestsAfter": requests["after"], "stages": rows}, "", "  ")
	if err := os.WriteFile(filepath.Join(*profilesDirectory, "diff-per-request.json"), append(encoded, '\n'), 0o644); err != nil {
		t.Fatal(err)
	}
}
