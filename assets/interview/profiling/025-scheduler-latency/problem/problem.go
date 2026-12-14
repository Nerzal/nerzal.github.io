// Package problem has a latency-sensitive request handler and a batch job that fans out CPU-bound goroutines on the same processors.
package problem

import (
	"hash/crc32"
	"sync"
)

const crunchSize = 64 << 10

// Crunch is one unit of batch work, about a millisecond of pure CPU and no blocking.
func Crunch(seed int) uint32 {
	buffer := make([]byte, crunchSize)
	var sum uint32
	for round := range 8 {
		for index := range buffer {
			buffer[index] = byte(seed + round + index*3)
		}
		sum ^= crc32.ChecksumIEEE(buffer)
	}
	return sum
}

// HandleRequest is the interactive path: a few microseconds of CPU.
func HandleRequest(seed int) uint32 {
	var small [2048]byte
	for index := range small {
		small[index] = byte(seed + index)
	}
	return crc32.ChecksumIEEE(small[:])
}

// BatchUnbounded starts one goroutine per item, the storm.
func BatchUnbounded(items int) {
	var group sync.WaitGroup
	for item := range items {
		group.Add(1)
		go func() {
			defer group.Done()
			Crunch(item)
		}()
	}
	group.Wait()
}

// BatchBounded processes the same items with a fixed number of workers.
func BatchBounded(items, workers int) {
	next := make(chan int)
	var group sync.WaitGroup
	for range workers {
		group.Add(1)
		go func() {
			defer group.Done()
			for item := range next {
				Crunch(item)
			}
		}()
	}
	for item := range items {
		next <- item
	}
	close(next)
	group.Wait()
}
