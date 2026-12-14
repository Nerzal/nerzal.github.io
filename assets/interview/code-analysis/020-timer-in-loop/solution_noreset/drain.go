package solution_noreset

import "time"

func Drain(events <-chan int, idle time.Duration) int {
	timer := time.NewTimer(idle)
	defer timer.Stop()
	processed := 0
	for {
		select {
		case <-events:
			processed++
		case <-timer.C:
			return processed
		}
	}
}
