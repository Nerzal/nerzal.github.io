package solution_perrow

import (
	"strconv"
	"time"
)

type Sample struct {
	At    time.Time
	Value float64
}

func EncodeSamples(samples []Sample, sink func([]byte)) {
	for _, sample := range samples {
		line := make([]byte, 0, 96)
		line = append(line, "ts="...)
		line = sample.At.UTC().AppendFormat(line, time.RFC3339Nano)
		line = append(line, " value="...)
		line = strconv.AppendFloat(line, sample.Value, 'g', -1, 64)
		line = append(line, '\n')
		sink(line)
	}
}
