package solution_rwmutex

import (
	"encoding/json"
	"sync"
)

var tags = []string{"region=eu-central", "host=ingest-01", "env=production", "team=storage", "kind=counter", "unit=requests"}

type entry struct {
	Name  string   `json:"name"`
	Count int      `json:"count"`
	Tags  []string `json:"tags"`
}

type Counter struct {
	mutex  sync.RWMutex
	counts map[string]int
}

func NewCounter() *Counter {
	return &Counter{counts: map[string]int{}}
}

func (counter *Counter) Record(name string) string {
	counter.mutex.Lock()
	defer counter.mutex.Unlock()
	counter.counts[name]++
	payload, _ := json.Marshal(entry{Name: name, Count: counter.counts[name], Tags: tags})
	return string(payload)
}
