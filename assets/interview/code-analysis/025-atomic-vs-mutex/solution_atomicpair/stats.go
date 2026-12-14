package solution_atomicpair

import "sync/atomic"

type Snapshot struct {
	Hits        int64
	LastError   string
	LastErrorAt int64
}

// Stats makes everything atomic, including the message and its time.
type Stats struct {
	hits        atomic.Int64
	lastError   atomic.Value
	lastErrorAt atomic.Int64

	// AfterMessageStore runs between the two stores of RecordError. A concurrent Snapshot can run there at any time.
	AfterMessageStore func()
}

func New() *Stats { return &Stats{} }

func (stats *Stats) Hit(worker int) {
	stats.hits.Add(1)
}

func (stats *Stats) RecordError(message string, at int64) {
	stats.lastError.Store(message)
	if stats.AfterMessageStore != nil {
		stats.AfterMessageStore()
	}
	stats.lastErrorAt.Store(at)
}

func (stats *Stats) Snapshot() Snapshot {
	message, _ := stats.lastError.Load().(string)
	return Snapshot{Hits: stats.hits.Load(), LastError: message, LastErrorAt: stats.lastErrorAt.Load()}
}
