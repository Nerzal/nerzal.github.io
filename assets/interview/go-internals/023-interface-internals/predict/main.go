package main

import (
	"fmt"
	"unsafe"
)

type counter struct{ n int }

func (c *counter) Inc() { c.n++ }

func main() {
	value := counter{n: 1}
	var box any = value
	value.n = 2
	fmt.Println(box.(counter).n, unsafe.Sizeof(box))

	defer func() { fmt.Println("recovered:", recover()) }()
	var left, right any = []int{1}, []int{1}
	fmt.Println(left == right)
}
