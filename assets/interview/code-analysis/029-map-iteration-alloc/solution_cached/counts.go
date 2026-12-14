package solution_cached

import (
	"maps"
	"slices"
	"sync"
)

type Entry struct {
	Key   string
	Count int
}

// Counts sorts the keys once and again only after a new key appeared.
type Counts struct {
	mutex  sync.Mutex
	counts map[string]int
	sorted []string
}

func New() *Counts { return &Counts{counts: map[string]int{}} }

func (counts *Counts) Add(key string) {
	counts.mutex.Lock()
	defer counts.mutex.Unlock()
	if _, known := counts.counts[key]; !known {
		counts.sorted = nil
	}
	counts.counts[key]++
}

func (counts *Counts) Snapshot() []Entry {
	counts.mutex.Lock()
	defer counts.mutex.Unlock()
	if counts.sorted == nil {
		counts.sorted = slices.Sorted(maps.Keys(counts.counts))
	}
	entries := make([]Entry, 0, len(counts.sorted))
	for _, key := range counts.sorted {
		entries = append(entries, Entry{Key: key, Count: counts.counts[key]})
	}
	return entries
}
