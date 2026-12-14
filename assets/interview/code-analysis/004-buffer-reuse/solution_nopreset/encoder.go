package solution_nopreset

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

var bufferPool = sync.Pool{New: func() any { return new(bytes.Buffer) }}

func EncodeRows(rows []Row, sink func([]byte)) {
	buffer := bufferPool.Get().(*bytes.Buffer)
	defer bufferPool.Put(buffer)
	for _, row := range rows {
		buffer.WriteString(row.Name)
		buffer.WriteByte(',')
		buffer.WriteString(strconv.FormatUint(row.ID, 10))
		buffer.WriteByte(',')
		buffer.WriteString(strconv.FormatFloat(row.Value, 'f', 3, 64))
		buffer.WriteByte('\n')
		sink(buffer.Bytes())
	}
}
