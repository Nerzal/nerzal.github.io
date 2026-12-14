package problem

import "sync"

// Counters counts events per key behind one mutex.
type Counters struct {
	mutex  sync.Mutex
	counts map[string]int
}

func NewCounters() *Counters {
	return &Counters{counts: map[string]int{}}
}

// Increment is called by every request goroutine.
func (counters *Counters) Increment(key string) {
	counters.mutex.Lock()
	defer counters.mutex.Unlock()
	counters.counts[key]++
}

// Get is called by the metrics endpoint.
func (counters *Counters) Get(key string) int {
	counters.mutex.Lock()
	defer counters.mutex.Unlock()
	return counters.counts[key]
}
