package solution_padded

import "unsafe"

// slot fills one 64-byte cache line on amd64 and arm64 server CPUs.
type slot struct {
	count int64
	_     [56]byte
}

type Counters struct {
	slots []slot
}

func New(workers int) *Counters {
	return &Counters{slots: make([]slot, workers)}
}

func (counters *Counters) Add(worker int) {
	counters.slots[worker].count++
}

func (counters *Counters) Total() int64 {
	var total int64
	for index := range counters.slots {
		total += counters.slots[index].count
	}
	return total
}

// SlotDistance reports the bytes between the first two slots, for the layout test.
func SlotDistance(counters *Counters) uintptr {
	return uintptr(unsafe.Pointer(&counters.slots[1])) - uintptr(unsafe.Pointer(&counters.slots[0]))
}
