package solution_pool

import (
	"bytes"
	"strconv"
	"sync"
)

type Row struct {
	ID    uint64
	Name  string
	Value float64
}

const maximumPooledCapacity = 64 << 10

var bufferPool = sync.Pool{New: func() any { return new(bytes.Buffer) }}

func EncodeRows(rows []Row, sink func([]byte)) {
	buffer := bufferPool.Get().(*bytes.Buffer)
	defer func() {
		if buffer.Cap() <= maximumPooledCapacity {
			bufferPool.Put(buffer)
		}
	}()
	scratch := make([]byte, 0, 32)
	for _, row := range rows {
		buffer.Reset()
		buffer.WriteString(row.Name)
		buffer.WriteByte(',')
		buffer.Write(strconv.AppendUint(scratch[:0], row.ID, 10))
		buffer.WriteByte(',')
		buffer.Write(strconv.AppendFloat(scratch[:0], row.Value, 'f', 3, 64))
		buffer.WriteByte('\n')
		sink(buffer.Bytes())
	}
}
