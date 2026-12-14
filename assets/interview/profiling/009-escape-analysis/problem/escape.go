package problem

// Event is a small record that functions in this file create.
type Event struct {
	ID   int
	Code int
}

// LastEvent returns a pointer to a local variable.
func LastEvent(codes []int) *Event {
	var last Event
	for index, code := range codes {
		last = Event{ID: index, Code: code}
	}
	return &last
}

// Boxed stores every code in a []any, so each int is converted to an interface value.
func Boxed(codes []int) []any {
	boxed := make([]any, 0, len(codes))
	for _, code := range codes {
		boxed = append(boxed, code)
	}
	return boxed
}

// NewCounter returns a closure that captures a local variable.
func NewCounter() func() int {
	count := 0
	return func() int {
		count++
		return count
	}
}

// Staging uses a large fixed-size buffer.
func Staging() int {
	buffer := make([]byte, 128<<10)
	buffer[0] = 1
	return int(buffer[0]) + len(buffer)
}
