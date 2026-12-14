package solution_sorted

import (
	"slices"
	"sync"
)

type Entry struct {
	Key   string
	Count int
}

// Counts keeps the entries sorted by key at all times. New keys are rare, so inserting into the slice is cheap enough.
type Counts struct {
	mutex   sync.Mutex
	entries []Entry
}

func New() *Counts { return &Counts{} }

func (counts *Counts) Add(key string) {
	counts.mutex.Lock()
	defer counts.mutex.Unlock()
	position, found := slices.BinarySearchFunc(counts.entries, key, func(entry Entry, key string) int {
		return compareKeys(entry.Key, key)
	})
	if found {
		counts.entries[position].Count++
		return
	}
	counts.entries = slices.Insert(counts.entries, position, Entry{Key: key, Count: 1})
}

func compareKeys(left, right string) int {
	switch {
	case left < right:
		return -1
	case left > right:
		return 1
	}
	return 0
}

func (counts *Counts) Snapshot() []Entry {
	counts.mutex.Lock()
	defer counts.mutex.Unlock()
	return slices.Clone(counts.entries)
}
