package solution_loop

import "hash/crc32"

func ChecksumAll(items [][]byte) []uint32 {
	sums := make([]uint32, len(items))
	for index, item := range items {
		sums[index] = crc32.ChecksumIEEE(item)
	}
	return sums
}
