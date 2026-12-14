package solution_arena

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
	backing := make([]Event, len(source))
	events := make([]*Event, len(source))
	for index, raw := range source {
		backing[index] = Event{ID: raw.ID, Timestamp: raw.Timestamp, Value: raw.Value, Kind: raw.Kind}
		events[index] = &backing[index]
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
