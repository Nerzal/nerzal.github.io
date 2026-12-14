// Package problem allocates in three sizes: 200 blocks of 64 KiB, 4000 buffers of 1 KiB and 500 tiny records of 32 bytes.
package problem

var sink [][]byte

// Big allocates 200 blocks of 64 KiB (12.5 MiB).
func Big() {
	for range 200 {
		sink = append(sink[:0], make([]byte, 64<<10))
	}
}

// Medium allocates 4000 buffers of 1 KiB (about 3.9 MiB).
func Medium() {
	for range 4000 {
		sink = append(sink[:0], make([]byte, 1<<10))
	}
}

// Tiny allocates 500 records of 32 bytes (15.6 KiB).
func Tiny() {
	for range 500 {
		sink = append(sink[:0], make([]byte, 32))
	}
}
