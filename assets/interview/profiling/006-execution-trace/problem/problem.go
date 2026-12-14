package problem

import (
	"crypto/sha256"
	"os"
	"sync"
)

// Cache is shared state that every request touches briefly.
type Cache struct {
	mutex sync.Mutex
	seen  map[int]int
}

func NewCache() *Cache {
	return &Cache{seen: map[int]int{}}
}

func (cache *Cache) record(id int, sum byte) {
	cache.mutex.Lock()
	defer cache.mutex.Unlock()
	cache.seen[id%64] += int(sum)
}

// Serve starts one goroutine per request.
func Serve(requests int) {
	cache, sink := NewCache(), openSink()
	defer sink.Close()

	var group sync.WaitGroup
	for id := range requests {
		group.Add(1)
		go func() {
			defer group.Done()
			handle(id, cache, sink, make([]byte, bufferSize))
		}()
	}
	group.Wait()
}

const bufferSize = 256 << 10

// handle fills a buffer, hashes it, updates the cache and logs a line.
func handle(id int, cache *Cache, sink *os.File, buffer []byte) {
	for index := range buffer {
		buffer[index] = byte(id + index)
	}
	sum := sha256.Sum256(buffer)
	cache.record(id, sum[0])
	sink.WriteString("request handled\n")
}

func openSink() *os.File {
	sink, err := os.OpenFile(os.DevNull, os.O_WRONLY, 0)
	if err != nil {
		panic(err)
	}
	return sink
}
