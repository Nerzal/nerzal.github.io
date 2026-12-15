// Package taskorder is the reference solution for exercise 015: Kahn's algorithm with a min-heap for the tie-break.
package taskorder

import (
	"container/heap"
	"slices"
)

// Order returns the tasks so that every task comes after the tasks it needs.
// Among tasks that are ready at the same time the alphabetically smallest runs first.
// A name that appears only as a dependency is a task without dependencies.
// When there is a cycle, order is empty and blocked lists the tasks that never became ready, sorted.
func Order(needs map[string][]string) (order []string, blocked []string) {
	waitingFor, dependents := buildGraph(needs)
	ready := &nameHeap{}
	for task, count := range waitingFor {
		if count == 0 {
			heap.Push(ready, task)
		}
	}
	for ready.Len() > 0 {
		task := heap.Pop(ready).(string)
		order = append(order, task)
		for _, dependent := range dependents[task] {
			waitingFor[dependent]--
			if waitingFor[dependent] == 0 {
				heap.Push(ready, dependent)
			}
		}
	}
	if len(order) == len(waitingFor) {
		return order, nil
	}
	return nil, unfinished(waitingFor)
}

// buildGraph counts the unmet dependencies per task and lists who waits for whom.
func buildGraph(needs map[string][]string) (waitingFor map[string]int, dependents map[string][]string) {
	waitingFor = map[string]int{}
	dependents = map[string][]string{}
	for task, dependencies := range needs {
		waitingFor[task] += 0
		for _, dependency := range dependencies {
			waitingFor[dependency] += 0
			waitingFor[task]++
			dependents[dependency] = append(dependents[dependency], task)
		}
	}
	return waitingFor, dependents
}

func unfinished(waitingFor map[string]int) []string {
	var names []string
	for task, count := range waitingFor {
		if count > 0 {
			names = append(names, task)
		}
	}
	slices.Sort(names)
	return names
}

type nameHeap []string

func (names nameHeap) Len() int           { return len(names) }
func (names nameHeap) Less(i, j int) bool { return names[i] < names[j] }
func (names nameHeap) Swap(i, j int)      { names[i], names[j] = names[j], names[i] }
func (names *nameHeap) Push(item any)     { *names = append(*names, item.(string)) }
func (names *nameHeap) Pop() any {
	old := *names
	last := old[len(old)-1]
	*names = old[:len(old)-1]
	return last
}
