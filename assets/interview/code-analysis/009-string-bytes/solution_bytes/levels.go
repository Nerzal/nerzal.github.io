package solution_bytes

import "bytes"

func CountLevel(fields [][]byte, level string) int {
	wanted := []byte(level)
	count := 0
	for _, field := range fields {
		if bytes.EqualFold(field, wanted) {
			count++
		}
	}
	return count
}
