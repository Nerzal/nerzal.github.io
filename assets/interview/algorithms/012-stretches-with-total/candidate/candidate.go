// Package candidate holds a solution written under interview pressure. It fails one test.
package candidate

// CountStretches returns how many contiguous stretches of values add up to target.
func CountStretches(values []int, target int) int {
	seen := make(map[int]int)
	prefix, stretches := 0, 0
	for _, value := range values {
		prefix += value
		stretches += seen[prefix-target]
		seen[prefix]++
	}
	return stretches
}
