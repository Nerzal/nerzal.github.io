package solution_contains

import "strings"

func CountVisible(names []string) int {
	visible := 0
	for _, name := range names {
		if !strings.Contains(name, "system.") && !strings.Contains(name, "_tmp") {
			visible++
		}
	}
	return visible
}
