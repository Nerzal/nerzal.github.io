// Package pairsunderbudget is the reference solution for exercise 004: two pointers on sorted prices.
package pairsunderbudget

// CountPairsWithinBudget counts the pairs of indices i < j whose prices add up to at most budget.
// prices must be sorted in ascending order.
func CountPairsWithinBudget(prices []int, budget int) int {
	count, left, right := 0, 0, len(prices)-1
	for left < right {
		if prices[left]+prices[right] <= budget {
			// Every item between left and right is at most as expensive as the right one, so all of them fit with left.
			count += right - left
			left++
		} else {
			right--
		}
	}
	return count
}
