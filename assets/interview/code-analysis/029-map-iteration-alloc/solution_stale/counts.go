package solution_stale

import (
	"maps"
	"slices"
	"sync"
)

type Entry struct {
	Key   string
	Count int
}

// Counts caches the sorted keys after the first Snapshot and never refreshes them.
type Counts struct {
	mutex  sync.Mutex
	counts map[string]int
	sorted []string
}

func New() *Counts { return &Counts{counts: map[string]int{}} }

func (counts *Counts) Add(key string) {
	counts.mutex.Lock()
	counts.counts[key]++
	counts.mutex.Unlock()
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
