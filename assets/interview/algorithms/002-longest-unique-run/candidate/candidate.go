// Package candidate holds a solution written under interview pressure. It fails one test.
package candidate

// LongestUniqueRun returns the length of the longest run of ids without a repeat.
func LongestUniqueRun(ids []string) int {
	lastIndex := make(map[string]int, len(ids))
	best, start := 0, 0
	for index, id := range ids {
		if previous, ok := lastIndex[id]; ok {
			start = previous + 1
		}
		lastIndex[id] = index
		best = max(best, index-start+1)
	}
	return best
}
