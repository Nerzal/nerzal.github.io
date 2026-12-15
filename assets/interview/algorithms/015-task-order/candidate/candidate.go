// Package candidate holds a solution written under interview pressure. It fails one test.
package candidate

import "slices"

// Order returns the tasks so that every task comes after the tasks it needs.
func Order(needs map[string][]string) (order []string, blocked []string) {
	waitingFor := map[string]int{}
	dependents := map[string][]string{}
	for task, dependencies := range needs {
		waitingFor[task] = len(dependencies)
		for _, dependency := range dependencies {
			dependents[dependency] = append(dependents[dependency], task)
		}
	}
	var ready []string
	for task, count := range waitingFor {
		if count == 0 {
			ready = append(ready, task)
		}
	}
	for len(ready) > 0 {
		slices.Sort(ready)
		task := ready[0]
		ready = ready[1:]
		order = append(order, task)
		for _, dependent := range dependents[task] {
			waitingFor[dependent]--
			if waitingFor[dependent] == 0 {
				ready = append(ready, dependent)
			}
		}
	}
	if len(order) == len(waitingFor) {
		return order, nil
	}
	for task, count := range waitingFor {
		if count > 0 {
			blocked = append(blocked, task)
		}
	}
	slices.Sort(blocked)
	return nil, blocked
}
