package solution_insert

import "slices"

func SortedValues(values []int) []int {
	sorted := make([]int, 0, len(values))
	for _, value := range values {
		position, _ := slices.BinarySearch(sorted, value)
		sorted = slices.Insert(sorted, position, value)
	}
	return sorted
}
