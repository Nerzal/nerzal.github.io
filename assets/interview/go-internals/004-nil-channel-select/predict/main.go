package main

import "fmt"

func merge(first, second <-chan int) int {
	sum := 0
	for first != nil || second != nil {
		select {
		case value, ok := <-first:
			if !ok {
				first = nil
				continue
			}
			sum += value
		case value, ok := <-second:
			if !ok {
				second = nil
				continue
			}
			sum += value
		}
	}
	return sum
}

func main() {
	first, second := make(chan int), make(chan int)
	go func() {
		defer close(first)
		for value := 1; value <= 3; value++ {
			first <- value
		}
	}()
	go func() {
		defer close(second)
		second <- 10
	}()
	fmt.Println("sum", merge(first, second))

	var none chan int
	select {
	case <-none:
		fmt.Println("received")
	default:
		fmt.Println("default")
	}
}
