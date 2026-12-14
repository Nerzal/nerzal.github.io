package problem

import (
	"errors"
	"time"
)

// ErrTimeout is returned when the lookup takes longer than the caller allows.
var ErrTimeout = errors.New("lookup timed out")

// Fetch asks a slow backend for a value and gives up after timeout.
func Fetch(key string, timeout time.Duration) (string, error) {
	results := make(chan string)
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

func slowLookup(key string) string {
	time.Sleep(50 * time.Millisecond)
	return "value:" + key
}
