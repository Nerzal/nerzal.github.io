package main

import "fmt"

func main() {
	jobs := make(chan int, 2)
	jobs <- 1
	jobs <- 2
	fmt.Println("queued", len(jobs), "of", cap(jobs))
	jobs <- 3
	fmt.Println("unreachable")
}
