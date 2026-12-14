package problem

import (
	"crypto/sha256"
	"strings"
)

// JoinConcat builds the result with += and copies it on every step.
func JoinConcat(items []string) string {
	result := ""
	for _, item := range items {
		result += item + ","
	}
	return result
}

// JoinBuilder builds the same result with strings.Builder.
func JoinBuilder(items []string) string {
	var result strings.Builder
	for _, item := range items {
		result.WriteString(item)
		result.WriteByte(',')
	}
	return result.String()
}

// JoinBuilderGrow reserves the final size first.
func JoinBuilderGrow(items []string) string {
	size := 0
	for _, item := range items {
		size += len(item) + 1
	}
	var result strings.Builder
	result.Grow(size)
	for _, item := range items {
		result.WriteString(item)
		result.WriteByte(',')
	}
	return result.String()
}

// Checksum is the function that did not change between the two versions.
func Checksum(items []string) [32]byte {
	hash := sha256.New()
	for _, item := range items {
		hash.Write([]byte(item))
	}
	var sum [32]byte
	copy(sum[:], hash.Sum(nil))
	return sum
}
