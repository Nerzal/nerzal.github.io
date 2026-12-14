// Package after adds an argument check with a formatted panic message. Clamp is no longer inlined.
package after

import "fmt"

// Clamp limits value to the range low..high and panics when the range is empty.
func Clamp(value, low, high int) int {
	if low > high {
		panic(fmt.Sprintf("clamp: low %d is greater than high %d", low, high))
	}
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
