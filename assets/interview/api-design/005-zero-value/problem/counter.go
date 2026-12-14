//go:build exercise

// This file is excluded from normal builds because go vet rejects it: that is part of the exercise.
package problem

import "sync"

// Counter counts events by name.
type Counter struct {
	mutex  sync.Mutex
	counts map[string]int
}

func NewCounter() *Counter { return &Counter{counts: map[string]int{}} }

func (c *Counter) Inc(name string) {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	c.counts[name]++
}

func (c Counter) Total() int {
	total := 0
	for _, count := range c.counts {
		total += count
	}
	return total
}

// Options is what a caller passes to a service. Metrics is optional.
type Options struct{ Metrics *Counter }

func Handle(options Options) { options.Metrics.Inc("handled") }
