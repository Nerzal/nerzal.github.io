package solution_sorted

import "slices"

func FilterKnown(candidates, known []string) []string {
	sortedKnown := slices.Sorted(slices.Values(known))
	result := make([]string, 0, len(candidates))
	for _, candidate := range candidates {
		if _, found := slices.BinarySearch(sortedKnown, candidate); found {
			result = append(result, candidate)
		}
	}
	return result
}
