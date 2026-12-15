package main

import "fmt"

func main() {
	base := make([]int, 3, 4)
	first := append(base, 1)
	second := append(base, 2)
	fmt.Println(first[3], second[3])

	third := append(first, 5)
	third[0] = 99
	fmt.Println(base[0], first[0], third[0])
}
