// Package problem encodes request events as newline-delimited JSON in three ways.
package problem

import (
	"bytes"
	"encoding/json"
	"fmt"
)

// Event fields are declared in alphabetical order of their JSON names, so all three encoders produce the same bytes.
type Event struct {
	ID      int      `json:"id"`
	Latency float64  `json:"latency"`
	Level   string   `json:"level"`
	Millis  int64    `json:"millis"`
	Name    string   `json:"name"`
	Tags    []string `json:"tags"`
}

func NewEvents(count int) []Event {
	events := make([]Event, count)
	for index := range events {
		events[index] = Event{ID: index, Latency: float64(index%97) / 7, Level: "info", Millis: 1_700_000_000_000 + int64(index), Name: fmt.Sprintf("GET /orders/%d", index%50), Tags: []string{"eu", "web"}}
	}
	return events
}

// EncodeMaps builds a map[string]any per event, the shape that grows when callers add fields ad hoc.
func EncodeMaps(events []Event) ([]byte, error) {
	var output []byte
	for _, event := range events {
		encoded, err := json.Marshal(map[string]any{"id": event.ID, "latency": event.Latency, "level": event.Level, "millis": event.Millis, "name": event.Name, "tags": event.Tags})
		if err != nil {
			return nil, err
		}
		output = append(append(output, encoded...), '\n')
	}
	return output, nil
}

// EncodeStructs marshals the typed struct: no map, no interface boxing, but still one buffer per call.
func EncodeStructs(events []Event) ([]byte, error) {
	var output []byte
	for _, event := range events {
		encoded, err := json.Marshal(event)
		if err != nil {
			return nil, err
		}
		output = append(append(output, encoded...), '\n')
	}
	return output, nil
}

// EncodeReused streams every event into one pre-sized buffer through a single Encoder.
func EncodeReused(buffer *bytes.Buffer, events []Event) error {
	buffer.Reset()
	buffer.Grow(len(events) * 96)
	encoder := json.NewEncoder(buffer)
	for _, event := range events {
		if err := encoder.Encode(event); err != nil {
			return err
		}
	}
	return nil
}
