package problem

import (
	"runtime"
	"sync"
)

var bufferPool = sync.Pool{New: func() any { return make([]byte, bufferSize) }}

// ServeBounded handles the same requests with one worker per CPU and reused buffers.
func ServeBounded(requests int) {
	cache, sink := NewCache(), openSink()
	defer sink.Close()

	ids := make(chan int)
	var group sync.WaitGroup
	for range runtime.GOMAXPROCS(0) {
		group.Add(1)
		go func() {
			defer group.Done()
			for id := range ids {
				buffer := bufferPool.Get().([]byte)
				handle(id, cache, sink, buffer)
				bufferPool.Put(buffer)
			}
		}()
	}
	for id := range requests {
		ids <- id
	}
	close(ids)
	group.Wait()
}
