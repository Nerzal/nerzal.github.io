package main

import (
	"fmt"
	"sync"
)

func main() {
	var once sync.Once
	func() {
		defer func() { fmt.Println("recovered:", recover()) }()
		once.Do(func() {
			fmt.Println("setup runs")
			panic("config missing")
		})
	}()
	once.Do(func() { fmt.Println("second setup runs") })
	fmt.Println("done")
}
