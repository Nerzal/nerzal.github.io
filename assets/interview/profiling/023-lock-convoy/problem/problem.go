// Package problem stores a checksum per key. Where the checksum is computed decides how long the lock is held.
package problem

import (
	"crypto/sha256"
	"sync"
)

type Store struct {
	mutex sync.Mutex
	sums  map[string][sha256.Size]byte
}

func NewStore() *Store { return &Store{sums: map[string][sha256.Size]byte{}} }

// PutLocked hashes the payload while holding the lock: the critical section is as long as the hash.
func (store *Store) PutLocked(key string, payload []byte) {
	store.mutex.Lock()
	defer store.mutex.Unlock()
	store.sums[key] = sha256.Sum256(payload)
}

// PutOutside hashes first and only publishes the result under the lock.
func (store *Store) PutOutside(key string, payload []byte) {
	sum := sha256.Sum256(payload)
	store.mutex.Lock()
	defer store.mutex.Unlock()
	store.sums[key] = sum
}

func (store *Store) Get(key string) [sha256.Size]byte {
	store.mutex.Lock()
	defer store.mutex.Unlock()
	return store.sums[key]
}

const shardCount = 16

// ShardedStore keeps the long critical section but spreads keys over 16 locks.
type ShardedStore struct{ shards [shardCount]*Store }

func NewShardedStore() *ShardedStore {
	var sharded ShardedStore
	for index := range sharded.shards {
		sharded.shards[index] = NewStore()
	}
	return &sharded
}

func (sharded *ShardedStore) PutLocked(key string, payload []byte) {
	sharded.shards[shardOf(key)].PutLocked(key, payload)
}

func (sharded *ShardedStore) Get(key string) [sha256.Size]byte {
	return sharded.shards[shardOf(key)].Get(key)
}

func shardOf(key string) int {
	var hash uint32 = 2166136261
	for index := range len(key) {
		hash = (hash ^ uint32(key[index])) * 16777619
	}
	return int(hash % shardCount)
}
