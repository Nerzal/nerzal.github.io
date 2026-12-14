// Package fixed keeps the argument check but moves the panic and its message into a function that is never inlined.
package fixed

import "fmt"

//go:noinline
func failEmptyRange(low, high int) {
	panic(fmt.Sprintf("clamp: low %d is greater than high %d", low, high))
}

// Clamp limits value to the range low..high and panics when the range is empty.
func Clamp(value, low, high int) int {
	if low > high {
		failEmptyRange(low, high)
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
