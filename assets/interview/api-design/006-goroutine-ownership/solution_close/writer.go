package solution_close

import (
	"errors"
	"sync"
	"time"
)

var ErrClosed = errors.New("writer: closed")

// Writer buffers rows and hands them to sink in batches every 10 ms.
// Call Close when done, or the background goroutine keeps running.
type Writer struct {
	rows chan string
	sink func([]string)
	stop chan struct{}
	done chan struct{}
	once sync.Once
}

func NewWriter(sink func([]string)) *Writer {
	w := &Writer{rows: make(chan string), sink: sink, stop: make(chan struct{}), done: make(chan struct{})}
	go w.loop()
	return w
}

func (w *Writer) Write(row string) error {
	if row == "" {
		return errors.New("writer: empty row")
	}
	select {
	case w.rows <- row:
		return nil
	case <-w.stop:
		return ErrClosed
	}
}

// Close flushes buffered rows, stops the goroutine and waits until it has exited.
// It is safe to call more than once.
func (w *Writer) Close() error {
	w.once.Do(func() { close(w.stop) })
	<-w.done
	return nil
}

func (w *Writer) loop() {
	defer close(w.done)
	ticker := time.NewTicker(10 * time.Millisecond)
	defer ticker.Stop()
	var batch []string
	flush := func() {
		if len(batch) > 0 {
			w.sink(batch)
			batch = nil
		}
	}
	for {
		select {
		case row := <-w.rows:
			batch = append(batch, row)
		case <-ticker.C:
			flush()
		case <-w.stop:
			flush()
			return
		}
	}
}
