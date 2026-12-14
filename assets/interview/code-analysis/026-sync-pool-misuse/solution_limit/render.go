package solution_limit

import (
	"bytes"
	"strconv"
	"sync"
)

type Row struct {
	ID   int64
	Name string
}

// maxPooledCapacity keeps one oversized request from pinning memory for later ones.
const maxPooledCapacity = 64 << 10

var buffers = sync.Pool{New: func() any { return new([]byte) }}

func Render(rows []Row) []byte {
	buffer := buffers.Get().(*[]byte)
	output := (*buffer)[:0]
	for _, row := range rows {
		output = strconv.AppendInt(output, row.ID, 10)
		output = append(output, ',')
		output = append(output, row.Name...)
		output = append(output, '\n')
	}
	result := bytes.Clone(output)
	if cap(output) <= maxPooledCapacity {
		*buffer = output
		buffers.Put(buffer)
	}
	return result
}

func PooledCapacity() int {
	buffer := buffers.Get().(*[]byte)
	defer buffers.Put(buffer)
	return cap(*buffer)
}
