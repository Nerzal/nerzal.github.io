// Package longestuniquerun is the reference solution for exercise 002: a sliding window with a last-seen map.
package longestuniquerun

// LongestUniqueRun returns the length of the longest run of consecutive ids in which no id appears twice.
func LongestUniqueRun(ids []string) int {
	lastIndex := make(map[string]int, len(ids))
	best, start := 0, 0
	for index, id := range ids {
		// An earlier copy only matters while it still lies inside the window.
		if previous, ok := lastIndex[id]; ok && previous >= start {
			start = previous + 1
		}
		lastIndex[id] = index
		best = max(best, index-start+1)
	}
	return best
}
