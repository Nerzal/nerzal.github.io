// Package problem holds two small pure functions to benchmark: a bit mixer and a maximum search.
package problem

// Mix scrambles the bits of value. It is pure and small enough to be inlined.
func Mix(value uint64) uint64 {
	value ^= value >> 33
	value *= 0xff51afd7ed558ccd
	value ^= value >> 29
	value *= 0xc4ceb9fe1a85ec53
	value ^= value >> 32
	value *= 0x9e3779b97f4a7c15
	value ^= value >> 31
	value *= 0xbf58476d1ce4e5b9
	return value ^ value>>30
}

// Largest returns the biggest element, or 0 for an empty slice.
func Largest(values []int) int {
	best := 0
	for _, value := range values {
		if value > best {
			best = value
		}
	}
	return best
}
