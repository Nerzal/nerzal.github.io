// Package stretcheswithtotal is the reference solution for exercise 012: prefix sums and a hash map of counts.
package stretcheswithtotal

// CountStretches returns how many contiguous stretches of values add up to target.
// Values may be negative.
func CountStretches(values []int, target int) int {
	// The empty prefix lets a stretch begin at the first value.
	seen := map[int]int{0: 1}
	prefix, stretches := 0, 0
	for _, value := range values {
		prefix += value
		// Look up before storing, so a stretch is never empty.
		stretches += seen[prefix-target]
		seen[prefix]++
	}
	return stretches
}
