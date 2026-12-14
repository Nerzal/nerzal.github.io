package solution_slicevalue

import (
	"bytes"
	"strconv"
	"sync"
)

type Row struct {
	ID   int64
	Name string
}

const maxPooledCapacity = 64 << 10

// The pool stores []byte values, so every Put converts the slice header into an interface.
var buffers = sync.Pool{New: func() any { return make([]byte, 0, 512) }}

func Render(rows []Row) []byte {
	buffer := buffers.Get().([]byte)[:0]
	for _, row := range rows {
		buffer = strconv.AppendInt(buffer, row.ID, 10)
		buffer = append(buffer, ',')
		buffer = append(buffer, row.Name...)
		buffer = append(buffer, '\n')
	}
	result := bytes.Clone(buffer)
	if cap(buffer) <= maxPooledCapacity {
		buffers.Put(buffer)
	}
	return result
}

func PooledCapacity() int {
	buffer := buffers.Get().([]byte)
	defer buffers.Put(buffer)
	return cap(buffer)
}
