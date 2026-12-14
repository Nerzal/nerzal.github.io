package problem

import "time"

// FetchBuffered is Fetch with room for the late answer, so the goroutine can always finish.
func FetchBuffered(key string, timeout time.Duration) (string, error) {
	results := make(chan string, 1)
	go func() {
		results <- slowLookup(key)
	}()

	select {
	case value := <-results:
		return value, nil
	case <-time.After(timeout):
		return "", ErrTimeout
	}
}
