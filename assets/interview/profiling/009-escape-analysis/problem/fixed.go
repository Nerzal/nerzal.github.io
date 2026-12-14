package problem

// LastEventValue returns the struct by value: the caller owns the copy and nothing has to live on the heap.
func LastEventValue(codes []int) Event {
	var last Event
	for index, code := range codes {
		last = Event{ID: index, Code: code}
	}
	return last
}

// Unboxed keeps the codes as plain ints.
func Unboxed(codes []int) []int {
	unboxed := make([]int, 0, len(codes))
	return append(unboxed, codes...)
}

// CounterState is a plain value; the caller decides where it lives.
type CounterState struct{ count int }

func (state *CounterState) Next() int {
	state.count++
	return state.count
}

// StagingReused takes a caller-provided buffer instead of allocating 128 KiB per call.
func StagingReused(buffer []byte) int {
	buffer[0] = 1
	return int(buffer[0]) + len(buffer)
}
