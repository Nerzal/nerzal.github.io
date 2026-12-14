package problem

import (
	"sort"
	"sync"
)

type Entry struct {
	Key   string
	Count int
}

// Counts holds one counter per label. Add runs often, Snapshot on every dashboard request.
type Counts struct {
	mutex  sync.Mutex
	counts map[string]int
}

func New() *Counts { return &Counts{counts: map[string]int{}} }

func (counts *Counts) Add(key string) {
	counts.mutex.Lock()
	counts.counts[key]++
	counts.mutex.Unlock()
}

// Snapshot returns all entries sorted by key.
func (counts *Counts) Snapshot() []Entry {
	counts.mutex.Lock()
	defer counts.mutex.Unlock()
	keys := []string{}
	for key := range counts.counts {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	entries := []Entry{}
	for _, key := range keys {
		entries = append(entries, Entry{Key: key, Count: counts.counts[key]})
	}
	return entries
}
