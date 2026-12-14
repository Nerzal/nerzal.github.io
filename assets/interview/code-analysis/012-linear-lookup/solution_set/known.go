package solution_set

func FilterKnown(candidates, known []string) []string {
	knownSet := make(map[string]struct{}, len(known))
	for _, name := range known {
		knownSet[name] = struct{}{}
	}
	result := make([]string, 0, len(candidates))
	for _, candidate := range candidates {
		if _, found := knownSet[candidate]; found {
			result = append(result, candidate)
		}
	}
	return result
}
