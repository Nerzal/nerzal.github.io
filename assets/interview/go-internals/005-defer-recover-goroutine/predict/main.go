package main

import "fmt"

func main() {
	defer func() {
		if reason := recover(); reason != nil {
			fmt.Println("recovered:", reason)
		}
	}()
	go func() {
		panic("boom")
	}()
	select {}
}
