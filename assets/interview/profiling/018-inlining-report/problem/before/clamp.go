// Package before is the original Clamp: small enough to be inlined.
package before

// Clamp limits value to the range low..high.
func Clamp(value, low, high int) int {
	if value < low {
		return low
	}
	if value > high {
		return high
	}
	return value
}

// Apply is the caller of Clamp that the benchmarks run.
func Apply(values []int) int {
	total := 0
	for _, value := range values {
		total += Clamp(value, 0, 100)
	}
	return total
}
