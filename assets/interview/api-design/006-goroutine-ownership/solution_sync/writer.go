package solution_sync

import (
	"errors"
	"sync"
)

const batchSize = 100

// Writer starts no goroutine. Callers decide when to Flush.
type Writer struct {
	mutex sync.Mutex
	batch []string
	sink  func([]string)
}

func NewWriter(sink func([]string)) *Writer { return &Writer{sink: sink} }

func (w *Writer) Write(row string) error {
	if row == "" {
		return errors.New("writer: empty row")
	}
	w.mutex.Lock()
	defer w.mutex.Unlock()
	w.batch = append(w.batch, row)
	if len(w.batch) >= batchSize {
		w.flushLocked()
	}
	return nil
}

func (w *Writer) Flush() {
	w.mutex.Lock()
	defer w.mutex.Unlock()
	w.flushLocked()
}

func (w *Writer) flushLocked() {
	if len(w.batch) > 0 {
		w.sink(w.batch)
		w.batch = nil
	}
}
