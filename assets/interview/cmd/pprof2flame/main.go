// Command pprof2flame turns a .pprof file into the flame.json an interview exercise renders,
// or into the top table of a heap profile.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"slices"
	"strings"

	"github.com/google/pprof/profile"
)

type flameProfile struct {
	TotalSeconds    float64      `json:"totalSeconds"`
	DurationSeconds float64      `json:"durationSeconds"`
	Command         string       `json:"command"`
	Frames          []flameFrame `json:"frames"`
	Top             []topRow     `json:"top"`
}

type options struct {
	input, output, rootName, command, sample string
	levers                                   []string
	maxFrames                                int
}

func main() {
	chosen := parseOptions()
	if err := run(chosen); err != nil {
		fmt.Fprintln(os.Stderr, "pprof2flame:", err)
		os.Exit(1)
	}
}

func parseOptions() options {
	var chosen options
	var levers string
	flag.StringVar(&chosen.input, "in", "", "input .pprof file")
	flag.StringVar(&chosen.output, "out", "", "output JSON file")
	flag.StringVar(&chosen.rootName, "root", "", "function whose callers are cut away, e.g. problem.FormatUserReport")
	flag.StringVar(&chosen.command, "command", "", "command shown to the learner")
	flag.StringVar(&chosen.sample, "sample", "cpu", "sample type: cpu, alloc_space or alloc_objects")
	flag.StringVar(&levers, "levers", "", "comma-separated function names that are never pruned")
	flag.IntVar(&chosen.maxFrames, "max-frames", 25, "upper bound for the frames in the flame graph")
	flag.Parse()
	chosen.levers = strings.Split(levers, ",")
	return chosen
}

func run(chosen options) error {
	loaded, err := readProfile(chosen.input)
	if err != nil {
		return err
	}
	sampleIndex, unit, err := findSample(loaded, chosen.sample)
	if err != nil {
		return err
	}
	stacks := cutAboveRoot(extractStacks(loaded, sampleIndex), chosen.rootName)
	rows := topByFlat(stacks, 6, chosen.levers, formatByUnit(unit))
	if chosen.sample != "cpu" {
		return writeJSON(chosen.output, rows)
	}
	return writeJSON(chosen.output, buildFlameProfile(loaded, stacks, rows, chosen))
}

func buildFlameProfile(loaded *profile.Profile, stacks []stack, rows []topRow, chosen options) flameProfile {
	protected := map[string]bool{}
	for _, lever := range chosen.levers {
		protected[lever] = true
	}
	tree := pruneToLimit(buildTree(stacks), 0.01, chosen.maxFrames, protected)
	return flameProfile{
		TotalSeconds:    roundSeconds(totalValue(stacks)),
		DurationSeconds: roundSeconds(loaded.DurationNanos),
		Command:         chosen.command,
		Frames:          flatten(tree, ownFunction),
		Top:             rows,
	}
}

func readProfile(path string) (*profile.Profile, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	return profile.Parse(file)
}

func findSample(loaded *profile.Profile, name string) (int, string, error) {
	index := slices.IndexFunc(loaded.SampleType, func(sample *profile.ValueType) bool { return sample.Type == name })
	if index < 0 {
		return 0, "", fmt.Errorf("sample type %q not in profile", name)
	}
	return index, loaded.SampleType[index].Unit, nil
}

// extractStacks lists locations leaf first and inlined lines innermost first, so the slice is reversed to root first.
func extractStacks(loaded *profile.Profile, sampleIndex int) []stack {
	stacks := make([]stack, 0, len(loaded.Sample))
	for _, sample := range loaded.Sample {
		var functions []string
		for _, location := range sample.Location {
			for _, line := range location.Line {
				functions = append(functions, shortName(line.Function.Name))
			}
		}
		slices.Reverse(functions)
		stacks = append(stacks, stack{functions: functions, value: sample.Value[sampleIndex]})
	}
	return stacks
}

func writeJSON(path string, content any) error {
	encoded, err := json.MarshalIndent(content, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, append(encoded, '\n'), 0o644)
}
