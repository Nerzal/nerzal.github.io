package solution_constructor

import "sync"

// Counter must be created with NewCounter.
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

func (c *Counter) Total() int {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	total := 0
	for _, count := range c.counts {
		total += count
	}
	return total
}
