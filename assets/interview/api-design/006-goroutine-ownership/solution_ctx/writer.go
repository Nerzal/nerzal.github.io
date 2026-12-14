package solution_ctx

import (
	"context"
	"errors"
	"time"
)

// Writer stops when the context passed to NewWriter is cancelled.
type Writer struct {
	rows chan string
	sink func([]string)
}

func NewWriter(ctx context.Context, sink func([]string)) *Writer {
	w := &Writer{rows: make(chan string), sink: sink}
	go w.loop(ctx)
	return w
}

func (w *Writer) Write(row string) error {
	if row == "" {
		return errors.New("writer: empty row")
	}
	w.rows <- row
	return nil
}

func (w *Writer) loop(ctx context.Context) {
	ticker := time.NewTicker(10 * time.Millisecond)
	defer ticker.Stop()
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
		case <-ctx.Done():
			if len(batch) > 0 {
				w.sink(batch)
			}
			return
		}
	}
}
