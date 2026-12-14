package problem

import "sync"

type Snapshot struct {
	Hits        int64
	LastError   string
	LastErrorAt int64
}

// Stats serves every request handler: Hit on each request, RecordError rarely.
type Stats struct {
	mutex       sync.Mutex
	hits        int64
	lastError   string
	lastErrorAt int64
}

func New() *Stats { return &Stats{} }

func (stats *Stats) Hit(worker int) {
	stats.mutex.Lock()
	stats.hits++
	stats.mutex.Unlock()
}

func (stats *Stats) RecordError(message string, at int64) {
	stats.mutex.Lock()
	stats.lastError = message
	stats.lastErrorAt = at
	stats.mutex.Unlock()
}

func (stats *Stats) Snapshot() Snapshot {
	stats.mutex.Lock()
	defer stats.mutex.Unlock()
	return Snapshot{Hits: stats.hits, LastError: stats.lastError, LastErrorAt: stats.lastErrorAt}
}
