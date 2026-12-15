// Package candidate holds a solution written under interview pressure. It fails one test.
package candidate

// DaysUntilHigher returns for every day the number of days until a higher load.
func DaysUntilHigher(loads []int) []int {
	waits := make([]int, len(loads))
	open := []int{}
	for today, load := range loads {
		for len(open) > 0 && loads[open[len(open)-1]] <= load {
			earlier := open[len(open)-1]
			open = open[:len(open)-1]
			waits[earlier] = today - earlier
		}
		open = append(open, today)
	}
	return waits
}
