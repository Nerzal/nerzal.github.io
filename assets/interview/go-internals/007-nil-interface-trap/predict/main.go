package main

import "fmt"

type notFound struct{}

func (*notFound) Error() string { return "not found" }

func find(id int) error {
	var failure *notFound
	if id > 0 {
		failure = &notFound{}
	}
	return failure
}

func main() {
	err := find(0)
	fmt.Println(err == nil)
	fmt.Printf("%T\n", err)
	var direct *notFound
	fmt.Println(direct == nil)
}
