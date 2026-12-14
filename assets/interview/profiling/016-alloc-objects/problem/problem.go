// Package problem has two allocators: one makes few large buffers, the other many tiny objects.
package problem

type token struct {
	next *token
	id   int
}

var (
	sinkBuffer []byte
	sinkToken  *token
)

// Buffers allocates 64 buffers of 1 MiB (64 MiB) and keeps only the last one.
func Buffers() {
	for range 64 {
		sinkBuffer = make([]byte, 1<<20)
	}
}

// Tokens allocates one million 16-byte objects with a pointer (about 15 MiB) and keeps only the last one.
func Tokens() {
	for index := range 1_000_000 {
		sinkToken = &token{id: index}
	}
}
