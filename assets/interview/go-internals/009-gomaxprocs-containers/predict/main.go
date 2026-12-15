package main

import (
	"fmt"
	"runtime"
)

func main() {
	previous := runtime.GOMAXPROCS(2)
	fmt.Println("previous:", previous)
	fmt.Println("now:", runtime.GOMAXPROCS(0))
}
