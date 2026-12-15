// Package mergemaintenancewindows is the reference solution for exercise 010: sort by start, then one sweep.
package mergemaintenancewindows

import (
	"cmp"
	"slices"
)

// MergeWindows merges overlapping or touching [start, end] windows and returns them sorted by start.
// It sorts a copy, so the caller's slice keeps its order.
func MergeWindows(windows [][2]int) [][2]int {
	sorted := slices.Clone(windows)
	slices.SortFunc(sorted, func(first, second [2]int) int { return cmp.Compare(first[0], second[0]) })
	var merged [][2]int
	for _, window := range sorted {
		last := len(merged) - 1
		if last >= 0 && window[0] <= merged[last][1] {
			merged[last][1] = max(merged[last][1], window[1])
			continue
		}
		merged = append(merged, window)
	}
	return merged
}
