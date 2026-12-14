// Package pipeline is a minimal bounded batcher: backpressure, size-or-time flush, draining shutdown.
package pipeline

import (
	"context"
	"errors"
	"sync"
	"time"
)

// Row is one encoded row.
type Row []byte

// FlushFunc writes one batch to the database. Retries and deduplication belong inside it.
type FlushFunc func(ctx context.Context, batch []Row) error

// Config bounds every resource of the batcher.
type Config struct {
	QueueRows     int           // capacity of the input channel, the backpressure point
	BatchRows     int           // flush when a worker holds this many rows
	FlushInterval time.Duration // flush a partial batch after this long
	Workers       int           // concurrent flushes, bounded by the database connection pool
}

// Batcher fans rows from many producers into a fixed number of batching workers.
type Batcher struct {
	config Config
	flush  FlushFunc
	rows   chan Row
	// closeGuard keeps Add from sending on a closed channel.
	closeGuard sync.RWMutex
	closed     bool
	workers    sync.WaitGroup
	errorsLock sync.Mutex
	failures   []error
}

// New starts the workers. They stop only when Close is called.
func New(config Config, flush FlushFunc) *Batcher {
	batcher := &Batcher{config: config, flush: flush, rows: make(chan Row, config.QueueRows)}
	for range config.Workers {
		batcher.workers.Go(func() { batcher.work() })
	}
	return batcher
}

// ErrClosed is returned by Add after Close.
var ErrClosed = errors.New("pipeline: batcher is closed")

// Add blocks while the queue is full. That block is the backpressure.
func (batcher *Batcher) Add(ctx context.Context, row Row) error {
	batcher.closeGuard.RLock()
	defer batcher.closeGuard.RUnlock()
	if batcher.closed {
		return ErrClosed
	}
	select {
	case batcher.rows <- row:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// Close stops intake, flushes everything that is queued and returns the flush errors.
func (batcher *Batcher) Close() error {
	batcher.closeGuard.Lock()
	if !batcher.closed {
		batcher.closed = true
		close(batcher.rows)
	}
	batcher.closeGuard.Unlock()
	batcher.workers.Wait()
	batcher.errorsLock.Lock()
	defer batcher.errorsLock.Unlock()
	return errors.Join(batcher.failures...)
}

func (batcher *Batcher) work() {
	ticker := time.NewTicker(batcher.config.FlushInterval)
	defer ticker.Stop()
	batch := make([]Row, 0, batcher.config.BatchRows)
	for {
		select {
		case row, open := <-batcher.rows:
			if !open {
				batcher.write(batch)
				return
			}
			batch = append(batch, row)
			if len(batch) >= batcher.config.BatchRows {
				batcher.write(batch)
				batch = make([]Row, 0, batcher.config.BatchRows)
			}
		case <-ticker.C:
			batcher.write(batch)
			batch = make([]Row, 0, batcher.config.BatchRows)
		}
	}
}

// write uses a fresh context so a draining shutdown is not cut short by the caller's cancelled one.
func (batcher *Batcher) write(batch []Row) {
	if len(batch) == 0 {
		return
	}
	if err := batcher.flush(context.Background(), batch); err != nil {
		batcher.errorsLock.Lock()
		batcher.failures = append(batcher.failures, err)
		batcher.errorsLock.Unlock()
	}
}
