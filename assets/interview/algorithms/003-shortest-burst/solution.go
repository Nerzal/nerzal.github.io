// Package shortestburst is the reference solution for exercise 003: a sliding window over positive counts.
package shortestburst

// ShortestBurst returns the length of the shortest run of consecutive seconds whose bytes add up to
// at least threshold, or 0 when no run reaches it. All counts are positive and threshold is at least 1.
func ShortestBurst(perSecond []int, threshold int) int {
	best, sum, start := 0, 0, 0
	for end, bytes := range perSecond {
		sum += bytes
		// Positive counts: dropping the oldest second can only lower the sum.
		for sum >= threshold {
			if length := end - start + 1; best == 0 || length < best {
				best = length
			}
			sum -= perSecond[start]
			start++
		}
	}
	return best
}
