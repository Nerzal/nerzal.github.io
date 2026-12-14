package problem

import (
	"hash/maphash"
	"sync"
)

// ReadWriteCounters swaps the mutex for an RWMutex so readers can overlap.
type ReadWriteCounters struct {
	mutex  sync.RWMutex
	counts map[string]int
}

func NewReadWriteCounters() *ReadWriteCounters {
	return &ReadWriteCounters{counts: map[string]int{}}
}

func (counters *ReadWriteCounters) Increment(key string) {
	counters.mutex.Lock()
	defer counters.mutex.Unlock()
	counters.counts[key]++
}

func (counters *ReadWriteCounters) Get(key string) int {
	counters.mutex.RLock()
	defer counters.mutex.RUnlock()
	return counters.counts[key]
}

const shardCount = 64

type shard struct {
	mutex  sync.Mutex
	counts map[string]int
}

// ShardedCounters splits the keys over independent mutexes.
type ShardedCounters struct {
	seed   maphash.Seed
	shards [shardCount]shard
}

func NewShardedCounters() *ShardedCounters {
	sharded := &ShardedCounters{seed: maphash.MakeSeed()}
	for index := range sharded.shards {
		sharded.shards[index].counts = map[string]int{}
	}
	return sharded
}

func (sharded *ShardedCounters) shardFor(key string) *shard {
	return &sharded.shards[maphash.String(sharded.seed, key)%shardCount]
}

func (sharded *ShardedCounters) Increment(key string) {
	target := sharded.shardFor(key)
	target.mutex.Lock()
	defer target.mutex.Unlock()
	target.counts[key]++
}

func (sharded *ShardedCounters) Get(key string) int {
	target := sharded.shardFor(key)
	target.mutex.Lock()
	defer target.mutex.Unlock()
	return target.counts[key]
}
