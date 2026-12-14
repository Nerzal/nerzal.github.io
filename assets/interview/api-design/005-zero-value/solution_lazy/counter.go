package solution_lazy

import "sync"

// Counter counts events by name. The zero value is ready to use, like sync.Mutex.
// A Counter must not be copied after first use. A nil *Counter is valid and counts nothing.
type Counter struct {
	mutex  sync.Mutex
	counts map[string]int
}

// NewCounter is kept for existing callers. A plain &Counter{} works the same.
func NewCounter() *Counter { return &Counter{} }

func (c *Counter) Inc(name string) {
	if c == nil {
		return
	}
	c.mutex.Lock()
	defer c.mutex.Unlock()
	if c.counts == nil {
		c.counts = map[string]int{}
	}
	c.counts[name]++
}

func (c *Counter) Total() int {
	if c == nil {
		return 0
	}
	c.mutex.Lock()
	defer c.mutex.Unlock()
	total := 0
	for _, count := range c.counts {
		total += count
	}
	return total
}

type Options struct{ Metrics *Counter }

func Handle(options Options) { options.Metrics.Inc("handled") }
