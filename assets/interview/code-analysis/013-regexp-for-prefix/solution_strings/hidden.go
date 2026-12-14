package solution_strings

import "strings"

func CountVisible(names []string) int {
	visible := 0
	for _, name := range names {
		if !strings.HasPrefix(name, "system.") && !strings.HasSuffix(name, "_tmp") {
			visible++
		}
	}
	return visible
}
