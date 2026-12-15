package main

import (
	"fmt"
	"sync"
)

func main() {
	counts := map[int]int{}
	var group sync.WaitGroup
	for worker := range 8 {
		group.Go(func() {
			for i := range 200000 {
				counts[worker*1000+i%1000]++
			}
		})
	}
	group.Wait()
	fmt.Println("entries:", len(counts))
}
