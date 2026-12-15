package main

import (
	"fmt"
	"runtime"
	"sync"
)

func main() {
	runtime.GOMAXPROCS(1)
	start := make(chan struct{})
	var ready, finished sync.WaitGroup
	for range 1000 {
		ready.Add(1)
		finished.Add(1)
		go func() {
			defer finished.Done()
			ready.Done()
			<-start
		}()
	}
	ready.Wait()
	fmt.Println("goroutines:", runtime.NumGoroutine())
	close(start)
	finished.Wait()
	fmt.Println("gomaxprocs:", runtime.GOMAXPROCS(0))
}
