// Package daysuntilhigherload is the reference solution for exercise 011: a monotonic stack of open days.
package daysuntilhigherload

// DaysUntilHigher returns for every day the number of days until a day with a strictly higher load.
// A day with no higher day after it gets 0.
func DaysUntilHigher(loads []int) []int {
	waits := make([]int, len(loads))
	// Indices whose answer is still open. Their loads never increase from bottom to top.
	open := []int{}
	for today, load := range loads {
		for len(open) > 0 && loads[open[len(open)-1]] < load {
			earlier := open[len(open)-1]
			open = open[:len(open)-1]
			waits[earlier] = today - earlier
		}
		open = append(open, today)
	}
	return waits
}
