package solution_buffered

import "hash/crc32"

type result struct {
	index int
	sum   uint32
}

func ChecksumAll(items [][]byte) []uint32 {
	results := make(chan result, len(items))
	for index, item := range items {
		go func() {
			results <- result{index: index, sum: crc32.ChecksumIEEE(item)}
		}()
	}
	sums := make([]uint32, len(items))
	for range items {
		received := <-results
		sums[received.index] = received.sum
	}
	return sums
}
