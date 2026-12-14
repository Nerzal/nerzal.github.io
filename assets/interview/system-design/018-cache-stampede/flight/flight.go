// Package flight collapses concurrent loads of the same key into one call.
// It is a small stdlib version of what golang.org/x/sync/singleflight does.
package flight

import (
	"errors"
	"sync"
)

// ErrLoadPanicked is returned to every waiter when the load function panics.
var ErrLoadPanicked = errors.New("flight: load function panicked")

type call struct {
	done  chan struct{}
	value any
	err   error
}

// Group runs at most one load per key at a time. The zero value is ready to use.
type Group struct {
	mutex sync.Mutex
	calls map[string]*call
}

// Do runs load for key. Callers that arrive while a load for the same key is
// running wait for it and share its result. Once it finishes, the next caller starts a new load.
func (group *Group) Do(key string, load func() (any, error)) (any, error) {
	group.mutex.Lock()
	if group.calls == nil {
		group.calls = map[string]*call{}
	}
	if running, found := group.calls[key]; found {
		group.mutex.Unlock()
		<-running.done
		return running.value, running.err
	}
	started := &call{done: make(chan struct{}), err: ErrLoadPanicked}
	group.calls[key] = started
	group.mutex.Unlock()

	defer func() {
		group.mutex.Lock()
		delete(group.calls, key)
		group.mutex.Unlock()
		close(started.done)
	}()
	started.value, started.err = load()
	return started.value, started.err
}
