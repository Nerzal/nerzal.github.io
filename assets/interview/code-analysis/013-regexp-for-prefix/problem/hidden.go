package problem

import "regexp"

var hiddenName = regexp.MustCompile(`^system\.|_tmp$`)

func CountVisible(names []string) int {
	visible := 0
	for _, name := range names {
		if !hiddenName.MatchString(name) {
			visible++
		}
	}
	return visible
}
