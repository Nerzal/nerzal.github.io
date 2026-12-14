package problem

import (
	"bytes"
	"strconv"
	"sync"
)

type Row struct {
	ID   int64
	Name string
}

var buffers = sync.Pool{New: func() any { return new([]byte) }}

// Render formats rows as lines of "id,name". The caller keeps the result.
func Render(rows []Row) []byte {
	buffer := buffers.Get().(*[]byte)
	defer buffers.Put(buffer)
	output := (*buffer)[:0]
	for _, row := range rows {
		output = strconv.AppendInt(output, row.ID, 10)
		output = append(output, ',')
		output = append(output, row.Name...)
		output = append(output, '\n')
	}
	*buffer = output
	return bytes.Clone(output)
}

// PooledCapacity reports the capacity of the buffer the next Render would reuse.
func PooledCapacity() int {
	buffer := buffers.Get().(*[]byte)
	defer buffers.Put(buffer)
	return cap(*buffer)
}
