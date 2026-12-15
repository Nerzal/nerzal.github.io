// Package pairwithsum is the reference solution for exercise 001: one pass over the amounts with a hash map.
package pairwithsum

// PairWithSum returns the indices first < second of two amounts that add up to target.
// With several pairs it picks the smallest second index, then the smallest first index.
// found is false when no pair exists.
func PairWithSum(amounts []int, target int) (first, second int, found bool) {
	firstIndex := make(map[int]int, len(amounts))
	for index, amount := range amounts {
		// Look up before storing, so an amount never pairs with itself.
		if earlier, ok := firstIndex[target-amount]; ok {
			return earlier, index, true
		}
		if _, ok := firstIndex[amount]; !ok {
			firstIndex[amount] = index
		}
	}
	return 0, 0, false
}
