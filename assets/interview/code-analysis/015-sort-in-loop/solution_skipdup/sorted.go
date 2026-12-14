package solution_skipdup

import "slices"

func SortedValues(values []int) []int {
	sorted := make([]int, 0, len(values))
	for _, value := range values {
		position, found := slices.BinarySearch(sorted, value)
		if found {
			continue
		}
		sorted = slices.Insert(sorted, position, value)
	}
	return sorted
}
