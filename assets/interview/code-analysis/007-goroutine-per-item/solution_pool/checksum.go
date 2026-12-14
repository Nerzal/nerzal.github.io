package solution_pool

import (
	"hash/crc32"
	"runtime"
	"sync"
)

func ChecksumAll(items [][]byte) []uint32 {
	sums := make([]uint32, len(items))
	workers := runtime.GOMAXPROCS(0)
	chunk := (len(items) + workers - 1) / workers
	var group sync.WaitGroup
	for start := 0; start < len(items); start += chunk {
		end := min(start+chunk, len(items))
		group.Go(func() {
			for index := start; index < end; index++ {
				sums[index] = crc32.ChecksumIEEE(items[index])
			}
		})
	}
	group.Wait()
	return sums
}
