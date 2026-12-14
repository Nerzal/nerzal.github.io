package problem

import "slices"

func SortedValues(values []int) []int {
	sorted := make([]int, 0, len(values))
	for _, value := range values {
		sorted = append(sorted, value)
		slices.Sort(sorted)
	}
	return sorted
}
