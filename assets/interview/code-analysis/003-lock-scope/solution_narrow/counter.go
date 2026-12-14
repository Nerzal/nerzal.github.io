package solution_narrow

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
	mutex  sync.Mutex
	counts map[string]int
}

func NewCounter() *Counter {
	return &Counter{counts: map[string]int{}}
}

func (counter *Counter) Record(name string) string {
	counter.mutex.Lock()
	counter.counts[name]++
	count := counter.counts[name]
	counter.mutex.Unlock()
	payload, _ := json.Marshal(entry{Name: name, Count: count, Tags: tags})
	return string(payload)
}
