// Every number in exercise.json is computed here. If you change one, change both.
package capacityplan_test

import (
	"math"
	"os"
	"strings"
	"testing"
)

const (
	appInstances     = 8
	appCPUPercent    = 35.0
	targetPercent    = 70.0
	dbNodes          = 6
	dbCPUPercent     = 50.0
	linkMBps         = 125.0
	usedMBps         = 40.0
	diskCapacityGBps = 4.0
	diskUsedGBps     = 1.2
	growthFactor     = 10.0
	growthDays       = 180
	leadDays         = 28
	nodeMonthEuro    = 1_000
	months           = 6
	poolPerInstance  = 50
	connectionLimit  = 1_000
	optimizedPercent = 60.0
	smallPoolPerInst = 20
)

func nodesFor(multiplier, workShare float64) int {
	return int(math.Ceil(dbNodes * dbCPUPercent / 100 * multiplier * workShare / (targetPercent / 100)))
}

func TestCapacityNumbers(t *testing.T) {
	appNeeded := int(math.Ceil(appInstances * appCPUPercent / 100 * growthFactor / (targetPercent / 100)))
	stagedExtra, upfrontExtra := 0, (nodesFor(growthFactor, 1)-dbNodes)*months
	for month := 1; month <= months; month++ {
		multiplier := math.Pow(growthFactor, float64(month)/months)
		stagedExtra += max(dbNodes, nodesFor(multiplier, 1)) - dbNodes
	}
	ints := []struct {
		name      string
		got, want int
	}{
		{"db nodes at 10x", nodesFor(growthFactor, 1), 43},
		{"db nodes optimized", nodesFor(growthFactor, optimizedPercent/100), 26},
		{"nodes saved", nodesFor(growthFactor, 1) - nodesFor(growthFactor, optimizedPercent/100), 17},
		{"app instances at 10x", appNeeded, 40},
		{"connections with old pool", appNeeded * poolPerInstance, 2_000},
		{"connections with small pool", appNeeded * smallPoolPerInst, 800},
		{"staged node-months", stagedExtra, 88},
		{"staged euro", stagedExtra * nodeMonthEuro, 88_000},
		{"upfront euro", upfrontExtra * nodeMonthEuro, 222_000},
		{"saving euro", (upfrontExtra - stagedExtra) * nodeMonthEuro, 134_000},
	}
	for _, check := range ints {
		if check.got != check.want {
			t.Errorf("%s = %d, want %d", check.name, check.got, check.want)
		}
	}
	floats := []struct {
		name      string
		got, want float64
	}{
		{"db headroom", targetPercent / dbCPUPercent, 1.4},
		{"app headroom", targetPercent / appCPUPercent, 2.0},
		{"network headroom", linkMBps * targetPercent / 100 / usedMBps, 2.19},
		{"disk headroom", diskCapacityGBps * targetPercent / 100 / diskUsedGBps, 2.33},
		{"days to 1.4x", growthDays * math.Log10(targetPercent/dbCPUPercent), 26},
		{"upfront to staged ratio", float64(upfrontExtra) / float64(stagedExtra), 2.5},
	}
	for _, check := range floats {
		if math.Abs(check.got-check.want) > 0.05*max(1, check.want/10) && math.Abs(check.got-check.want) > 0.4 {
			t.Errorf("%s = %.3f, want about %.2f", check.name, check.got, check.want)
		}
	}
	if days := growthDays * math.Log10(targetPercent/dbCPUPercent); days >= leadDays {
		t.Errorf("1.4x arrives after %.1f days, which must be below the lead time %d", days, leadDays)
	}
}

func TestExerciseTextMatchesNumbers(t *testing.T) {
	raw, err := os.ReadFile("exercise.json")
	if err != nil {
		t.Fatal(err)
	}
	text := string(raw)
	for _, needle := range []string{
		"70 / 50 = 1.4", "70 / 50 = dem 1,4-Fachen", "2.19", "2,19", "2.33", "2,33", "about 26 days", "etwa 26 Tagen", "28 days", "28 Tage",
		"= 43", "= 40", "2,000", "2.000", "800 connections", "88,000", "88.000", "222,000", "222.000", "134,000", "134.000", "26 nodes", "26 Knoten", "17,000", "17.000",
	} {
		if !strings.Contains(text, needle) {
			t.Errorf("exercise.json does not mention %q", needle)
		}
	}
}
