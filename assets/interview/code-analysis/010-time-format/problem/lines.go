package problem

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
		line := "ts=" + sample.At.UTC().Format(time.RFC3339Nano) + " value=" + strconv.FormatFloat(sample.Value, 'g', -1, 64) + "\n"
		sink([]byte(line))
	}
}
