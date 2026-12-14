package solution_cut

import "strings"

func CountVisible(names []string) int {
	visible := 0
	for _, name := range names {
		_, isSystem := strings.CutPrefix(name, "system.")
		_, isTemporary := strings.CutSuffix(name, "_tmp")
		if !isSystem && !isTemporary {
			visible++
		}
	}
	return visible
}
