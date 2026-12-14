package problem

import (
	"strconv"
	"strings"
)

// Handle builds one response line per request and returns its length.
func Handle(id int) int {
	var parts []string
	for offset := range 16 {
		parts = append(parts, strconv.Itoa(id+offset))
	}
	return len(strings.Join(parts, ","))
}
