package solution_sharded

import (
	"sync"
	"sync/atomic"
)

type Snapshot struct {
	Hits        int64
	LastError   string
	LastErrorAt int64
}

const shardCount = 32

// shard owns one 64-byte cache line.
type shard struct {
	hits atomic.Int64
	_    [56]byte
}

type Stats struct {
	shards      [shardCount]shard
	mutex       sync.Mutex
	lastError   string
	lastErrorAt int64
}

func New() *Stats { return &Stats{} }

// Hit takes any stable number per caller, for example a worker index.
func (stats *Stats) Hit(worker int) {
	stats.shards[worker%shardCount].hits.Add(1)
}

func (stats *Stats) RecordError(message string, at int64) {
	stats.mutex.Lock()
	stats.lastError = message
	stats.lastErrorAt = at
	stats.mutex.Unlock()
}

func (stats *Stats) Snapshot() Snapshot {
	var hits int64
	for index := range stats.shards {
		hits += stats.shards[index].hits.Load()
	}
	stats.mutex.Lock()
	defer stats.mutex.Unlock()
	return Snapshot{Hits: hits, LastError: stats.lastError, LastErrorAt: stats.lastErrorAt}
}
