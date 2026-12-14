package solution_timer

import "time"

func Drain(events <-chan int, idle time.Duration) int {
	timer := time.NewTimer(idle)
	defer timer.Stop()
	processed := 0
	for {
		select {
		case <-events:
			processed++
			timer.Reset(idle)
		case <-timer.C:
			return processed
		}
	}
}
