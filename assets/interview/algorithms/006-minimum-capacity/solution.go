// Package minimumcapacity is the reference solution for exercise 006: binary search on the answer.
package minimumcapacity

// MinimumCapacity returns the smallest capacity with which the invoices, taken in order, fit into at most
// batches consecutive nights. Every size is positive. No invoices need capacity 0.
func MinimumCapacity(sizes []int, batches int) int {
	// The answer is at least the largest invoice and at most the sum of all of them.
	low, high := 0, 0
	for _, size := range sizes {
		low = max(low, size)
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

// nightsNeeded greedily fills each night until the next invoice would not fit. capacity must be at least the largest size.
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
