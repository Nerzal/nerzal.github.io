//go:build practice

// Package practice is your attempt. Run: go test -tags practice ./algorithms/013-lru-cache/practice
package practice

// Cache keeps at most capacity entries and evicts the least recently used one.
type Cache struct{}

// New returns an empty cache. capacity must be at least 1.
func New(capacity int) *Cache {
	return &Cache{}
}

// Get returns the value for key and marks the key as most recently used.
func (cache *Cache) Get(key int) (int, bool) {
	return 0, false
}

// Put stores the value, marks the key as most recently used and evicts the oldest key when the cache is full.
func (cache *Cache) Put(key, value int) {}
