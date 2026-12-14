package problem

// Run sends the numbers 0..count-1 from a producer stage to a consumer stage and returns a checksum.
// onProduce runs for every produced item and onFirstConsume once, when the consumer gets its first item. Both may be nil.
func Run(count int, onProduce, onFirstConsume func()) int {
	items := make(chan int, 64)
	go func() {
		defer close(items)
		for item := range count {
			if onProduce != nil {
				onProduce()
			}
			items <- item
		}
	}()
	total, first := 0, true
	for item := range items {
		if first && onFirstConsume != nil {
			onFirstConsume()
		}
		first = false
		total += item * item % 1000
	}
	return total
}
