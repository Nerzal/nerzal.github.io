// Package problem allocates buffers the way a service does when a traffic spike fans in: many megabyte-sized buffers at once.
package problem

const megabyte = 1 << 20

// Buffers is a set of 1 MiB buffers whose pages are all touched, so they count as resident memory.
type Buffers [][]byte

// NewBuffers allocates count buffers of 1 MiB and writes to every page.
func NewBuffers(count int) Buffers {
	buffers := make(Buffers, count)
	for index := range buffers {
		buffer := make([]byte, megabyte)
		for offset := 0; offset < len(buffer); offset += 4096 {
			buffer[offset] = 1
		}
		buffers[index] = buffer
	}
	return buffers
}

// Retainer keeps buffers reachable for as long as the program runs, the shape of a real leak (a growing cache, a registry that is never pruned).
type Retainer struct{ kept []Buffers }

func (retainer *Retainer) Keep(buffers Buffers) { retainer.kept = append(retainer.kept, buffers) }
