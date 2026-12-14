package problem

import "crypto/sha256"

// Work is a fixed amount of CPU-bound work that the overhead measurement runs with and without a CPU profile.
func Work() [32]byte {
	sum := sha256.Sum256([]byte("production profiling"))
	for range 3_000_000 {
		sum = sha256.Sum256(sum[:])
	}
	return sum
}
