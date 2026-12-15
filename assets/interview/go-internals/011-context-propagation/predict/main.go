package main

import (
	"context"
	"fmt"
	"time"
)

func main() {
	parent, cancelParent := context.WithCancel(context.Background())
	child, cancelChild := context.WithTimeout(parent, time.Hour)
	defer cancelChild()
	cancelParent()
	<-child.Done()
	fmt.Println("child:", child.Err())
	fmt.Println("detached:", context.WithoutCancel(child).Err())

	root := context.Background()
	branch, cancelBranch := context.WithCancel(root)
	cancelBranch()
	fmt.Println("branch:", branch.Err(), "root:", root.Err())
}
