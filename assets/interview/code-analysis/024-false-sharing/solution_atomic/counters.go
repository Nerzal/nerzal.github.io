package solution_atomic

import "sync/atomic"

type Counters struct {
	counts []atomic.Int64
}

func New(workers int) *Counters {
	return &Counters{counts: make([]atomic.Int64, workers)}
}

func (counters *Counters) Add(worker int) {
	counters.counts[worker].Add(1)
}

func (counters *Counters) Total() int64 {
	var total int64
	for index := range counters.counts {
		total += counters.counts[index].Load()
	}
	return total
}
