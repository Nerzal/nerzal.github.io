// Package toperrorcodes is the reference solution for exercise 009: count in a map, keep a min-heap of size k.
package toperrorcodes

import "container/heap"

type entry struct {
	code  string
	count int
}

// ranksBelow reports whether first is weaker than second: fewer requests, or the same count and a later code.
func ranksBelow(first, second entry) bool {
	if first.count != second.count {
		return first.count < second.count
	}
	return first.code > second.code
}

// weakestFirst is a min-heap that keeps the weakest kept entry on top, so it can be evicted in O(log k).
type weakestFirst []entry

func (entries weakestFirst) Len() int           { return len(entries) }
func (entries weakestFirst) Less(i, j int) bool { return ranksBelow(entries[i], entries[j]) }
func (entries weakestFirst) Swap(i, j int)      { entries[i], entries[j] = entries[j], entries[i] }
func (entries *weakestFirst) Push(item any)     { *entries = append(*entries, item.(entry)) }
func (entries *weakestFirst) Pop() any {
	old := *entries
	last := old[len(old)-1]
	*entries = old[:len(old)-1]
	return last
}

// TopCodes returns the k most frequent codes, highest count first.
// Codes with the same count come in alphabetical order.
// It returns every distinct code when there are fewer than k, and nothing when k <= 0.
func TopCodes(codes []string, k int) []string {
	if k <= 0 {
		return nil
	}
	counts := map[string]int{}
	for _, code := range codes {
		counts[code]++
	}
	kept := &weakestFirst{}
	for code, count := range counts {
		contender := entry{code, count}
		if kept.Len() < k {
			heap.Push(kept, contender)
		} else if ranksBelow((*kept)[0], contender) {
			(*kept)[0] = contender
			heap.Fix(kept, 0)
		}
	}
	// The heap pops the weakest first, so fill the result from the back.
	result := make([]string, kept.Len())
	for position := len(result) - 1; position >= 0; position-- {
		result[position] = heap.Pop(kept).(entry).code
	}
	return result
}
