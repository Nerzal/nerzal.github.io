// Package problem joins 100 numbers into a comma-separated string in three ways.
package problem

import (
	"strconv"
	"strings"
)

// JoinConcat grows the result with +=, which copies the whole string every time.
func JoinConcat(numbers []int) string {
	result := ""
	for index, number := range numbers {
		if index > 0 {
			result += ","
		}
		result += strconv.Itoa(number)
	}
	return result
}

// JoinBuilder appends to a strings.Builder that grows on demand.
func JoinBuilder(numbers []int) string {
	var builder strings.Builder
	for index, number := range numbers {
		if index > 0 {
			builder.WriteByte(',')
		}
		builder.WriteString(strconv.Itoa(number))
	}
	return builder.String()
}

// JoinPrealloc reserves the final size once.
func JoinPrealloc(numbers []int) string {
	var builder strings.Builder
	builder.Grow(len(numbers) * 4)
	for index, number := range numbers {
		if index > 0 {
			builder.WriteByte(',')
		}
		builder.WriteString(strconv.Itoa(number))
	}
	return builder.String()
}
