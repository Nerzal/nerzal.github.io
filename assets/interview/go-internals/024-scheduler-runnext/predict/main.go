package main

import (
	"fmt"
	"runtime"
	"sync"
)

func main() {
	runtime.GOMAXPROCS(1)
	var group sync.WaitGroup
	for id := range 3 {
		group.Go(func() { fmt.Println("goroutine", id) })
	}
	group.Wait()
}
