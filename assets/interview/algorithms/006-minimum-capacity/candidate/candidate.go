// Package candidate holds a solution written under interview pressure. It fails one test.
package candidate

// MinimumCapacity returns the smallest capacity that fits the invoices into at most batches nights.
func MinimumCapacity(sizes []int, batches int) int {
	low, high := 0, 0
	for _, size := range sizes {
		high += size
	}
	for low < high {
		middle := low + (high-low)/2
		if nightsNeeded(sizes, middle) <= batches {
			high = middle
		} else {
			low = middle + 1
		}
	}
	return low
}

func nightsNeeded(sizes []int, capacity int) int {
	nights, load := 1, 0
	for _, size := range sizes {
		if load+size > capacity {
			nights++
			load = 0
		}
		load += size
	}
	return nights
}
