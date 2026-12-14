package main

import (
	"fmt"
	"math"
	"strings"
)

func roundSeconds(nanoseconds int64) float64 {
	return math.Round(float64(nanoseconds)/1e6) / 1e3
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
