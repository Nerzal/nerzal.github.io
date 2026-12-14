package solution_lowerlevel

import "strings"

func CountLevel(fields [][]byte, level string) int {
	wanted := strings.ToLower(level)
	count := 0
	for _, field := range fields {
		if strings.ToLower(string(field)) == wanted {
			count++
		}
	}
	return count
}
