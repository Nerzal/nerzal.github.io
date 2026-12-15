package timers

import "time"

// StaleValueAfterReset reports what a receive sees after an expired timer
// that nobody has read from is reset.
func StaleValueAfterReset() (length int, active bool, stale bool) {
	timer := time.NewTimer(time.Second)
	time.Sleep(2 * time.Second)
	length = len(timer.C)
	active = timer.Reset(time.Hour)
	select {
	case <-timer.C:
		stale = true
	default:
	}
	return length, active, stale
}
