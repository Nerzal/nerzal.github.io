package solution_local

// Counters hands every worker a private counter that it flushes once at the end.
type Counters struct {
	totals chan int64
}

func New(workers int) *Counters {
	return &Counters{totals: make(chan int64, workers)}
}

// Worker is owned by one goroutine and lives in its stack frame or its own allocation.
type Worker struct {
	count int64
}

func (worker *Worker) Add() { worker.count++ }

// Flush publishes the private count; call it once per worker.
func (counters *Counters) Flush(worker *Worker) { counters.totals <- worker.count }

// Total collects the flushed counts of the given number of workers.
func (counters *Counters) Total(workers int) int64 {
	var total int64
	for range workers {
		total += <-counters.totals
	}
	return total
}
