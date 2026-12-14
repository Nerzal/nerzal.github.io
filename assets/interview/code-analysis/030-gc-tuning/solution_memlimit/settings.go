package solution_memlimit

import "runtime/debug"

// Configure turns the proportional trigger off and lets a soft memory limit decide when to collect.
// limitBytes must leave room above the live heap, or the collector runs almost continuously.
func Configure(limitBytes int64) (restore func()) {
	previousPercent := debug.SetGCPercent(-1)
	previousLimit := debug.SetMemoryLimit(limitBytes)
	return func() {
		debug.SetMemoryLimit(previousLimit)
		debug.SetGCPercent(previousPercent)
	}
}
