//go:build practice

// Package practice is your attempt. Run: go test -tags practice ./algorithms/015-task-order/practice
package practice

// Order returns the tasks so that every task comes after the tasks it needs.
// Among tasks that are ready at the same time the alphabetically smallest runs first.
// A name that appears only as a dependency is a task without dependencies.
// When there is a cycle, order is empty and blocked lists the tasks that never became ready, sorted.
func Order(needs map[string][]string) (order []string, blocked []string) {
	return nil, nil
}
