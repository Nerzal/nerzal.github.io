package solution_batch

const batchSize = 256

// Run sends batches of up to 256 items, so one channel operation moves many items.
func Run(count int, onProduce, onFirstConsume func()) int {
	batches := make(chan []int, 4)
	go func() {
		defer close(batches)
		batch := make([]int, 0, batchSize)
		for item := range count {
			if onProduce != nil {
				onProduce()
			}
			batch = append(batch, item)
			if len(batch) == batchSize {
				batches <- batch
				batch = make([]int, 0, batchSize)
			}
		}
		if len(batch) > 0 {
			batches <- batch
		}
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
