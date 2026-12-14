// Package problem scores words with a deliberately simple call chain: Score -> scoreWord -> hashWord.
package problem

import "strings"

// Score adds up the score of every word.
func Score(words []string) int {
	total := 0
	for _, word := range words {
		total += scoreWord(word)
	}
	return total
}

func scoreWord(word string) int {
	return hashWord(strings.ToLower(word)) % 1000
}

// hashWord is FNV-style hashing repeated rounds times to give the profile something to measure.
//
//go:noinline
func hashWord(word string) int {
	hash := uint32(2166136261)
	for round := 0; round < 200; round++ {
		for index := 0; index < len(word); index++ {
			hash ^= uint32(word[index])
			hash *= 16777619
		}
	}
	return int(hash)
}
