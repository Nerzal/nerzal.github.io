package solution_cache

import (
	"strconv"
	"time"
)

type Sample struct {
	At    time.Time
	Value float64
}

var formatted = map[time.Time]string{}

func EncodeSamples(samples []Sample, sink func([]byte)) {
	for _, sample := range samples {
		text, found := formatted[sample.At]
		if !found {
			text = sample.At.UTC().Format(time.RFC3339Nano)
			formatted[sample.At] = text
		}
		sink([]byte("ts=" + text + " value=" + strconv.FormatFloat(sample.Value, 'g', -1, 64) + "\n"))
	}
}
