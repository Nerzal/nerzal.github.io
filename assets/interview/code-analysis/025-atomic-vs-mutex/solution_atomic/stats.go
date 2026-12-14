package solution_atomic

import (
	"sync"
	"sync/atomic"
)

type Snapshot struct {
	Hits        int64
	LastError   string
	LastErrorAt int64
}

// Stats keeps the hot counter lock free and the message/time pair under a mutex.
type Stats struct {
	hits        atomic.Int64
	mutex       sync.Mutex
	lastError   string
	lastErrorAt int64
}

func New() *Stats { return &Stats{} }

func (stats *Stats) Hit(worker int) {
	stats.hits.Add(1)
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
	return Snapshot{Hits: stats.hits.Load(), LastError: stats.lastError, LastErrorAt: stats.lastErrorAt}
}
