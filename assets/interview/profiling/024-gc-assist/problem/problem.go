// Package problem simulates request handlers that allocate a lot next to a large pointer-rich live heap.
package problem

import (
	"hash/crc32"
	"sync"
)

const (
	chunkSize  = 1024
	chunkCount = 64
)

type node struct {
	next    *node
	id      int
	payload [4]int
}

// LiveHeap is a long-lived, pointer-rich structure such as an in-memory index. The GC has to walk it in every cycle.
type LiveHeap struct{ nodes []*node }

func NewLiveHeap(count int) *LiveHeap {
	nodes := make([]*node, count)
	for index := range nodes {
		nodes[index] = &node{id: index}
		if index > 0 {
			nodes[index].next = nodes[index/2]
		}
	}
	return &LiveHeap{nodes: nodes}
}

func (heap *LiveHeap) Len() int { return len(heap.nodes) }

// HandleAllocating builds a response from 64 separate 1 KiB chunks and joins them: about 130 KiB allocated per request.
func HandleAllocating(requestID int) uint32 {
	chunks := make([][]byte, 0, chunkCount)
	for index := range chunkCount {
		chunk := make([]byte, chunkSize)
		fill(chunk, requestID+index)
		chunks = append(chunks, chunk)
	}
	joined := make([]byte, 0, chunkCount*chunkSize)
	for _, chunk := range chunks {
		joined = append(joined, chunk...)
	}
	return crc32.ChecksumIEEE(joined)
}

var bufferPool = sync.Pool{New: func() any { buffer := make([]byte, chunkCount*chunkSize); return &buffer }}

// HandlePooled writes the same bytes into one pooled buffer and allocates nothing in the steady state.
func HandlePooled(requestID int) uint32 {
	holder := bufferPool.Get().(*[]byte)
	defer bufferPool.Put(holder)
	buffer := *holder
	for index := range chunkCount {
		fill(buffer[index*chunkSize:(index+1)*chunkSize], requestID+index)
	}
	return crc32.ChecksumIEEE(buffer)
}

func fill(chunk []byte, seed int) {
	for index := range chunk {
		chunk[index] = byte(seed + index*7)
	}
}
