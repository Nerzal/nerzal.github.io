package selectfairness_test

import "testing"

// With two ready cases select neither alternates strictly nor prefers the first one.
func TestChoiceIsNeitherStrictTurnsNorFirstCase(t *testing.T) {
	first, second := make(chan int, 1), make(chan int, 1)
	var sequence []int
	for range 400 {
		first <- 1
		second <- 1
		select {
		case <-first:
			sequence = append(sequence, 1)
			<-second
		case <-second:
			sequence = append(sequence, 2)
			<-first
		}
	}
	repeats, firstWins := 0, 0
	for position, winner := range sequence {
		if winner == 1 {
			firstWins++
		}
		if position > 0 && winner == sequence[position-1] {
			repeats++
		}
	}
	// A fair coin repeats about 200 times in 399 pairs. Strict turns would repeat 0 times.
	if repeats == 0 || firstWins == 0 || firstWins == len(sequence) {
		t.Fatalf("repeats %d, first wins %d of %d", repeats, firstWins, len(sequence))
	}
}

func TestSelectWithDefaultDoesNotBlock(t *testing.T) {
	empty := make(chan int)
	select {
	case <-empty:
		t.Fatal("received from an empty channel")
	default:
	}
}
