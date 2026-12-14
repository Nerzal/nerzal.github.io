// Package problem simulates a service with a 32 MiB in-memory cache that answers requests with a 256 KiB response buffer.
package problem

const (
	cacheBlocks   = 1024
	blockSize     = 32 << 10
	responseBytes = 256 << 10
)

// Cache is the long-lived data that stays on the heap for the whole run.
type Cache struct {
	blocks [][]byte
}

// NewCache fills the cache with 1024 blocks of 32 KiB.
func NewCache() *Cache {
	cache := &Cache{blocks: make([][]byte, cacheBlocks)}
	for index := range cache.blocks {
		cache.blocks[index] = make([]byte, blockSize)
		cache.blocks[index][0] = byte(index)
	}
	return cache
}

// RespondAllocating builds the response in a fresh buffer per request.
func (cache *Cache) RespondAllocating(request int) int {
	return fill(make([]byte, responseBytes), cache, request)
}

// RespondReusing builds the response in a buffer the caller owns and passes in again.
func (cache *Cache) RespondReusing(buffer []byte, request int) int {
	return fill(buffer[:responseBytes], cache, request)
}

// NewResponseBuffer returns a buffer that is big enough for RespondReusing.
func NewResponseBuffer() []byte { return make([]byte, responseBytes) }

func fill(buffer []byte, cache *Cache, request int) int {
	block := cache.blocks[request%cacheBlocks]
	sum := 0
	for index := range buffer {
		buffer[index] = block[index%blockSize] + byte(request)
		sum += int(buffer[index])
	}
	return sum
}
