package main

import (
	"fmt"
	"sync/atomic"
)

var (
	data  int
	ready atomic.Bool
)

func main() {
	go func() {
		data = 42
		ready.Store(true)
	}()
	for !ready.Load() {
	}
	fmt.Println(data)
}
