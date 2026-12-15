package main

import "fmt"

func main() {
	first, second := make(chan int, 1), make(chan int, 1)
	var firstWins, secondWins int
	for range 1000 {
		first <- 1
		second <- 1
		select {
		case <-first:
			firstWins++
			<-second
		case <-second:
			secondWins++
			<-first
		}
	}
	fmt.Println(firstWins > 0, secondWins > 0)
}
