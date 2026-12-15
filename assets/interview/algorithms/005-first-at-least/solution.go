// Package firstatleast is the reference solution for exercise 005: a lower bound with binary search.
package firstatleast

// FirstAtLeast returns the index of the first timestamp that is at least start, or len(timestamps)
// when every timestamp is older. timestamps must be sorted in ascending order.
func FirstAtLeast(timestamps []int, start int) int {
	// The answer lies in [low, high]. high = len(timestamps) is a valid answer: no line matches.
	low, high := 0, len(timestamps)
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
