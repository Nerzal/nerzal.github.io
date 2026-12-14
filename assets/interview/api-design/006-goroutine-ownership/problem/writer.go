package problem

import (
	"errors"
	"time"
)

// Writer buffers rows and hands them to sink in batches every 10 ms.
type Writer struct {
	rows chan string
	sink func([]string)
}

func NewWriter(sink func([]string)) *Writer {
	w := &Writer{rows: make(chan string, 16), sink: sink}
	go w.loop()
	return w
}

func (w *Writer) Write(row string) error {
	if row == "" {
		return errors.New("writer: empty row")
	}
	w.rows <- row
	return nil
}

func (w *Writer) loop() {
	ticker := time.NewTicker(10 * time.Millisecond)
	var batch []string
	for {
		select {
		case row := <-w.rows:
			batch = append(batch, row)
		case <-ticker.C:
			if len(batch) > 0 {
				w.sink(batch)
				batch = nil
			}
		}
	}
}
