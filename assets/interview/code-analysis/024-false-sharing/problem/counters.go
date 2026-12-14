package problem

// Counters holds one row counter per worker goroutine.
type Counters struct {
	counts []int64
}

func New(workers int) *Counters {
	return &Counters{counts: make([]int64, workers)}
}

// Add is called only by the worker that owns the slot.
func (counters *Counters) Add(worker int) {
	counters.counts[worker]++
}

func (counters *Counters) Total() int64 {
	var total int64
	for _, count := range counters.counts {
		total += count
	}
	return total
}
