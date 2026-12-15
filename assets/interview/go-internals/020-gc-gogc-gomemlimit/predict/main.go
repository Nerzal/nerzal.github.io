package main

import (
	"fmt"
	"runtime/debug"
)

func main() {
	fmt.Println("gogc:", debug.SetGCPercent(100))
	fmt.Println("limit:", debug.SetMemoryLimit(-1))
}
