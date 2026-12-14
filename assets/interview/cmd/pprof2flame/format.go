package main

import (
	"fmt"
	"math"
	"strings"
)

func roundSeconds(nanoseconds int64) float64 {
	return roundValue(nanoseconds, 1e9)
}

// roundValue divides by the unit size and keeps three decimals.
func roundValue(value int64, divisor float64) float64 {
	return math.Round(float64(value)/divisor*1e3) / 1e3
}

// scaleDivisor is how many raw units make one printed unit; the default is seconds for time and 1 for counts.
func scaleDivisor(scale, unit string) float64 {
	switch scale {
	case "ms", "mb":
		return 1e6
	case "s":
		return 1e9
	case "count":
		return 1
	}
	if unit == "nanoseconds" {
		return 1e9
	}
	return 1
}

// unitLabel is the unit the viewer prints next to frame values; empty means seconds (the CPU default).
func unitLabel(scale, unit string) string {
	switch scale {
	case "mb":
		return "MB"
	case "ms":
		return "ms"
	case "count":
		return ""
	case "s":
		return ""
	}
	if unit == "nanoseconds" {
		return ""
	}
	return unit
}

func formatByScale(scale, unit string) func(int64) string {
	switch scale {
	case "mb":
		return func(value int64) string { return fmt.Sprintf("%.2f MB", float64(value)/1e6) }
	case "ms":
		return func(value int64) string { return fmt.Sprintf("%.2f ms", float64(value)/1e6) }
	case "count":
		return func(value int64) string { return fmt.Sprintf("%d", value) }
	}
	return formatByUnit(unit)
}

func percent(part, total int64) string {
	return fmt.Sprintf("%.1f%%", float64(part)*100/float64(total))
}

func formatByUnit(unit string) func(int64) string {
	switch unit {
	case "nanoseconds":
		return func(value int64) string { return fmt.Sprintf("%.2fs", float64(value)/1e9) }
	case "bytes":
		return func(value int64) string { return fmt.Sprintf("%.2f GB", float64(value)/1e9) }
	default:
		return func(value int64) string { return fmt.Sprintf("%.2fM", float64(value)/1e6) }
	}
}

// shortName removes the module path from a function name: example.com/a/b.Func becomes b.Func.
func shortName(name string) string {
	slash := strings.LastIndex(name, "/")
	if slash < 0 || !strings.Contains(name[:strings.Index(name, "/")], ".") {
		return name
	}
	return name[slash+1:]
}
