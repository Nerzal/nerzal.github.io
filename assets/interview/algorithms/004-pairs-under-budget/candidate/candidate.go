// Package candidate holds a solution written under interview pressure. It fails one test.
package candidate

// CountPairsWithinBudget counts the pairs of items whose prices add up to at most budget.
func CountPairsWithinBudget(prices []int, budget int) int {
	count, left, right := 0, 0, len(prices)-1
	for left < right {
		if prices[left]+prices[right] <= budget {
			count += right - left - 1
			left++
		} else {
			right--
		}
	}
	return count
}
