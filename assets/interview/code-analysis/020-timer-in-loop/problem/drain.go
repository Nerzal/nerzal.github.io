package problem

import "time"

func Drain(events <-chan int, idle time.Duration) int {
	processed := 0
	for {
		select {
		case <-events:
			processed++
		case <-time.After(idle):
			return processed
		}
	}
}
