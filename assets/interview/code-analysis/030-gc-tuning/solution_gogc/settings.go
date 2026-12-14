package solution_gogc

import "runtime/debug"

// Configure lets the heap grow to five times the live data before the next cycle starts.
// The old value is returned so a test can restore it.
func Configure() (restore func()) {
	previous := debug.SetGCPercent(400)
	return func() { debug.SetGCPercent(previous) }
}
