// Package candidate holds a solution written under interview pressure. It fails one test.
package candidate

// PairWithSum returns the indices of two amounts that add up to target.
func PairWithSum(amounts []int, target int) (first, second int, found bool) {
	firstIndex := make(map[int]int, len(amounts))
	for index, amount := range amounts {
		if _, ok := firstIndex[amount]; !ok {
			firstIndex[amount] = index
		}
		if earlier, ok := firstIndex[target-amount]; ok {
			return earlier, index, true
		}
	}
	return 0, 0, false
}
