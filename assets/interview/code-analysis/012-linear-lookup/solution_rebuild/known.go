package solution_rebuild

func FilterKnown(candidates, known []string) []string {
	result := make([]string, 0, len(candidates))
	for _, candidate := range candidates {
		knownSet := make(map[string]struct{}, len(known))
		for _, name := range known {
			knownSet[name] = struct{}{}
		}
		if _, found := knownSet[candidate]; found {
			result = append(result, candidate)
		}
	}
	return result
}
