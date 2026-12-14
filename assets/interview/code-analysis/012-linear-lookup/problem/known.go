package problem

import "slices"

func FilterKnown(candidates, known []string) []string {
	result := make([]string, 0, len(candidates))
	for _, candidate := range candidates {
		if slices.Contains(known, candidate) {
			result = append(result, candidate)
		}
	}
	return result
}
