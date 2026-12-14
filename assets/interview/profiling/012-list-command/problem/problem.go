// Package problem counts log lines that mention a user name.
package problem

import "strings"

// CountMentions returns how many log lines contain name, ignoring case.
func CountMentions(lines []string, name string) int {
	count := 0
	wanted := strings.ToLower(name)
	for _, line := range lines {
		lower := strings.ToLower(line)
		if strings.Contains(lower, wanted) {
			count++
		}
	}
	return count
}
