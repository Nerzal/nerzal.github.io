package solution_values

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

func LoadEvents(source []Raw) []Event {
	events := make([]Event, len(source))
	for index, raw := range source {
		events[index] = Event{ID: raw.ID, Timestamp: raw.Timestamp, Value: raw.Value, Kind: raw.Kind}
	}
	return events
}

func SumKind(events []Event, kind uint32) float64 {
	total := 0.0
	for index := range events {
		if events[index].Kind == kind {
			total += events[index].Value
		}
	}
	return total
}
