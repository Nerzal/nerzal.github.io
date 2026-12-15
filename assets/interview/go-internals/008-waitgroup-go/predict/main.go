package main

import (
	"fmt"
	"sync"
	"sync/atomic"
)

func main() {
	var group sync.WaitGroup
	var total atomic.Int64
	for value := 1; value <= 4; value++ {
		group.Go(func() { total.Add(int64(value)) })
	}
	group.Wait()
	fmt.Println("total", total.Load())

	group.Add(1)
	group.Done()
	group.Done()
}
