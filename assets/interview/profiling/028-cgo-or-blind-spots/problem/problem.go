// Package problem has three small programs that a CPU profile describes badly: waiting for a downstream reply, waiting for a child process, and CPU burned in another process.
package problem

import (
	"crypto/sha256"
	"sync"
	"time"
)

// Burn does a fixed amount of hashing work: rounds x 4 KiB of SHA-256.
func Burn(rounds int) byte {
	var payload [4096]byte
	var sum byte
	for round := range rounds {
		payload[0] = byte(round)
		digest := sha256.Sum256(payload[:])
		sum ^= digest[0]
	}
	return sum
}

// CallDownstream makes calls from callers goroutines. Every call does a little work, then waits for a reply that a separate goroutine sends after the downstream delay.
func CallDownstream(callers, callsEach int, downstream time.Duration) {
	var group sync.WaitGroup
	for range callers {
		group.Add(1)
		go func() {
			defer group.Done()
			for range callsEach {
				Burn(20)
				reply := make(chan struct{})
				go func() { time.Sleep(downstream); close(reply) }()
				<-reply
			}
		}()
	}
	group.Wait()
}
