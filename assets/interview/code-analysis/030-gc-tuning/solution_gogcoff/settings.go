package solution_gogcoff

import "runtime/debug"

// Configure switches the collector off. Nothing is ever collected, so the heap only grows.
func Configure() (restore func()) {
	previous := debug.SetGCPercent(-1)
	return func() { debug.SetGCPercent(previous) }
}
