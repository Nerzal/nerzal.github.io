// Package candidate holds a solution written under interview pressure. It fails one test.
package candidate

// ShortestBurst returns the length of the shortest run of seconds that reaches threshold bytes.
func ShortestBurst(perSecond []int, threshold int) int {
	best, sum, start := 0, 0, 0
	for end, bytes := range perSecond {
		sum += bytes
		for sum > threshold {
			if length := end - start + 1; best == 0 || length < best {
				best = length
			}
			sum -= perSecond[start]
			start++
		}
	}
	return best
}
