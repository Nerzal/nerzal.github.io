package closesemantics_test

import "testing"

func panicValue(f func()) (reason any) {
	defer func() { reason = recover() }()
	f()
	return nil
}

func TestCloseTwiceAndCloseNilPanic(t *testing.T) {
	closed := make(chan int)
	close(closed)
	if got := panicValue(func() { close(closed) }); got == nil || got.(error).Error() != "close of closed channel" {
		t.Fatalf("second close: %v", got)
	}
	var none chan int
	if got := panicValue(func() { close(none) }); got == nil || got.(error).Error() != "close of nil channel" {
		t.Fatalf("close(nil): %v", got)
	}
}

func TestCloseWakesEveryReceiver(t *testing.T) {
	done := make(chan struct{})
	woken := make(chan int, 3)
	for id := range 3 {
		go func() {
			<-done
			woken <- id
		}()
	}
	close(done)
	seen := map[int]bool{}
	for range 3 {
		seen[<-woken] = true
	}
	if len(seen) != 3 {
		t.Fatalf("woken receivers: %v", seen)
	}
}
