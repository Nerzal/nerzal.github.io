package main

import (
	"fmt"
	"runtime"
	"sync"
)

func main() {
	var lock sync.RWMutex
	lock.RLock()
	go func() {
		lock.Lock()
		lock.Unlock()
	}()
	for lock.TryRLock() {
		lock.RUnlock()
		runtime.Gosched()
	}
	fmt.Println("second RLock refused while a writer waits")
	lock.RLock()
	fmt.Println("unreachable")
}
