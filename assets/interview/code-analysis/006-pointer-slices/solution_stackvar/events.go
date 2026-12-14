package solution_stackvar

type Raw struct {
	ID        uint64
	Timestamp int64
	Value     float64
	Kind      uint32
}

type Event struct {
	ID        uint64
	Timestamp int64
	Value     float64
	Kind      uint32
}

func LoadEvents(source []Raw) []*Event {
	events := make([]*Event, 0, len(source))
	for _, raw := range source {
		event := Event{ID: raw.ID, Timestamp: raw.Timestamp, Value: raw.Value, Kind: raw.Kind}
		events = append(events, &event)
	}
	return events
}

func SumKind(events []*Event, kind uint32) float64 {
	total := 0.0
	for _, event := range events {
		if event.Kind == kind {
			total += event.Value
		}
	}
	return total
}
