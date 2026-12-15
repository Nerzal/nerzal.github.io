package main

import "fmt"

var (
	data  int
	ready bool
)

func main() {
	go func() {
		data = 42
		ready = true
	}()
	for !ready {
	}
	fmt.Println(data)
}
