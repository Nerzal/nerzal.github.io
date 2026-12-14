package problem

import "strings"

func CountLevel(fields [][]byte, level string) int {
	count := 0
	for _, field := range fields {
		text := string(field)
		if strings.ToLower(text) == strings.ToLower(level) {
			count++
		}
	}
	return count
}
