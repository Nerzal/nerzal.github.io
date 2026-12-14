//go:build fixed

// Package problem builds a text report. This file is the version after the fix: one pre-sized builder, no per-line string.
package problem

import (
	"fmt"
	"strings"
)

// Report returns one "id: name" line per record.
func Report(names []string) string {
	var report strings.Builder
	report.Grow(len(names) * 16)
	for index, name := range names {
		fmt.Fprintf(&report, "%d: %s\n", index, name)
	}
	return report.String()
}
