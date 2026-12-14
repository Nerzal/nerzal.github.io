package solution_append

import (
	"strconv"
	"time"
)

type Sample struct {
	At    time.Time
	Value float64
}

func EncodeSamples(samples []Sample, sink func([]byte)) {
	buffer := make([]byte, 0, 96)
	for _, sample := range samples {
		buffer = append(buffer[:0], "ts="...)
		buffer = sample.At.UTC().AppendFormat(buffer, time.RFC3339Nano)
		buffer = append(buffer, " value="...)
		buffer = strconv.AppendFloat(buffer, sample.Value, 'g', -1, 64)
		buffer = append(buffer, '\n')
		sink(buffer)
	}
}
