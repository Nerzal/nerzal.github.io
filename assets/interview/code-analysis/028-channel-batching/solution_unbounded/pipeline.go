package solution_unbounded

// Run collects everything first and sends it as one batch.
func Run(count int, onProduce, onFirstConsume func()) int {
	batches := make(chan []int, 1)
	go func() {
		defer close(batches)
		all := make([]int, 0, 1024)
		for item := range count {
			if onProduce != nil {
				onProduce()
			}
			all = append(all, item)
		}
		batches <- all
	}()
	total, first := 0, true
	for batch := range batches {
		if first && onFirstConsume != nil {
			onFirstConsume()
		}
		first = false
		for _, item := range batch {
			total += item * item % 1000
		}
	}
	return total
}
