package nilchannelselect_test

import "testing"

// A closed channel is ready at every select, so the loop would spin on zero values.
func TestClosedChannelIsAlwaysReady(t *testing.T) {
	closed := make(chan int)
	close(closed)
	for round := range 1000 {
		select {
		case value, ok := <-closed:
			if ok || value != 0 {
				t.Fatalf("round %d: value %d ok %v", round, value, ok)
			}
		default:
			t.Fatalf("round %d: closed channel was not ready", round)
		}
	}
}

func TestNilChannelNeverReady(t *testing.T) {
	var none chan int
	for range 1000 {
		select {
		case <-none:
			t.Fatal("received from a nil channel")
		case none <- 1:
			t.Fatal("sent on a nil channel")
		default:
		}
	}
}
