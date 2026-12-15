// Package candidate holds a solution written under interview pressure. It fails one test.
package candidate

// FirstAtLeast returns the index of the first timestamp that is at least start.
func FirstAtLeast(timestamps []int, start int) int {
	low, high := 0, len(timestamps)-1
	for low < high {
		middle := low + (high-low)/2
		if timestamps[middle] < start {
			low = middle + 1
		} else {
			high = middle
		}
	}
	return low
}
