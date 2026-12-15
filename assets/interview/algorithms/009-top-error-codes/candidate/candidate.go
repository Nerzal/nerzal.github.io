// Package candidate holds a solution written under interview pressure. It fails one test.
package candidate

import "container/heap"

type entry struct {
	code  string
	count int
}

func ranksBelow(first, second entry) bool {
	if first.count != second.count {
		return first.count < second.count
	}
	return first.code > second.code
}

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

// TopCodes returns the k most frequent codes.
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
	result := make([]string, 0, kept.Len())
	for kept.Len() > 0 {
		result = append(result, heap.Pop(kept).(entry).code)
	}
	return result
}
