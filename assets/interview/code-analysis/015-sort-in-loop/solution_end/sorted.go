package solution_end

import "slices"

func SortedValues(values []int) []int {
	sorted := make([]int, 0, len(values))
	sorted = append(sorted, values...)
	slices.Sort(sorted)
	return sorted
}
