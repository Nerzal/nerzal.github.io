package solution_shards

import (
	"encoding/json"
	"hash/maphash"
	"sync"
)

const shardCount = 16

var tags = []string{"region=eu-central", "host=ingest-01", "env=production", "team=storage", "kind=counter", "unit=requests"}

type entry struct {
	Name  string   `json:"name"`
	Count int      `json:"count"`
	Tags  []string `json:"tags"`
}

type shard struct {
	mutex  sync.Mutex
	counts map[string]int
}

type Counter struct {
	seed   maphash.Seed
	shards [shardCount]shard
}

func NewCounter() *Counter {
	counter := &Counter{seed: maphash.MakeSeed()}
	for index := range counter.shards {
		counter.shards[index].counts = map[string]int{}
	}
	return counter
}

func (counter *Counter) Record(name string) string {
	target := &counter.shards[maphash.String(counter.seed, name)%shardCount]
	target.mutex.Lock()
	target.counts[name]++
	count := target.counts[name]
	target.mutex.Unlock()
	payload, _ := json.Marshal(entry{Name: name, Count: count, Tags: tags})
	return string(payload)
}
