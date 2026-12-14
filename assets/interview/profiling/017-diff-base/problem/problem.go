//go:build !fixed

// Package problem builds a text report. This file is the version before the fix (fixed.go, build tag "fixed", is the version after it).
package problem

import "fmt"

// Report returns one "id: name" line per record.
func Report(names []string) string {
	report := ""
	for index, name := range names {
		line := fmt.Sprintf("%d: %s\n", index, name)
		report += line
	}
	return report
}
