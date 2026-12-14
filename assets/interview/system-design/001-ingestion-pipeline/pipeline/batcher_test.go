package pipeline_test

import (
	"context"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"nerzal.github.io/interview/system-design/001-ingestion-pipeline/pipeline"
)

type recorder struct {
	lock    sync.Mutex
	batches [][]pipeline.Row
}

func (r *recorder) flush(_ context.Context, batch []pipeline.Row) error {
	r.lock.Lock()
	defer r.lock.Unlock()
	r.batches = append(r.batches, batch)
	return nil
}

func (r *recorder) rowCount() int {
	r.lock.Lock()
	defer r.lock.Unlock()
	total := 0
	for _, batch := range r.batches {
		total += len(batch)
	}
	return total
}

func TestCloseDrainsEveryRowInBoundedBatches(t *testing.T) {
	const rowCount, batchRows = 10_000, 100
	rec := &recorder{}
	batcher := pipeline.New(pipeline.Config{QueueRows: 200, BatchRows: batchRows, FlushInterval: time.Hour, Workers: 4}, rec.flush)
	var producers sync.WaitGroup
	for range 4 {
		producers.Go(func() {
			for range rowCount / 4 {
				if err := batcher.Add(context.Background(), pipeline.Row("x")); err != nil {
					t.Error(err)
				}
			}
		})
	}
	producers.Wait()
	if err := batcher.Close(); err != nil {
		t.Fatal(err)
	}
	if got := rec.rowCount(); got != rowCount {
		t.Fatalf("flushed %d rows, want %d", got, rowCount)
	}
	for _, batch := range rec.batches {
		if len(batch) > batchRows {
			t.Fatalf("batch of %d rows exceeds %d", len(batch), batchRows)
		}
	}
}

func TestPartialBatchFlushesOnInterval(t *testing.T) {
	rec := &recorder{}
	batcher := pipeline.New(pipeline.Config{QueueRows: 10, BatchRows: 1000, FlushInterval: 10 * time.Millisecond, Workers: 1}, rec.flush)
	if err := batcher.Add(context.Background(), pipeline.Row("x")); err != nil {
		t.Fatal(err)
	}
	deadline := time.Now().Add(2 * time.Second)
	for rec.rowCount() == 0 && time.Now().Before(deadline) {
		time.Sleep(5 * time.Millisecond)
	}
	if rec.rowCount() != 1 {
		t.Fatal("partial batch was not flushed by the timer")
	}
	if err := batcher.Close(); err != nil {
		t.Fatal(err)
	}
}

func TestSlowDatabaseBlocksProducersInsteadOfGrowingMemory(t *testing.T) {
	release := make(chan struct{})
	var flushes atomic.Int32
	blocked := func(ctx context.Context, _ []pipeline.Row) error {
		flushes.Add(1)
		<-release
		return nil
	}
	batcher := pipeline.New(pipeline.Config{QueueRows: 2, BatchRows: 1, FlushInterval: time.Hour, Workers: 1}, blocked)
	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()
	var err error
	for range 100 {
		if err = batcher.Add(ctx, pipeline.Row("x")); err != nil {
			break
		}
	}
	if err != context.DeadlineExceeded {
		t.Fatalf("Add error = %v, want context.DeadlineExceeded", err)
	}
	close(release)
	if closeErr := batcher.Close(); closeErr != nil {
		t.Fatal(closeErr)
	}
}

func TestAddAfterCloseFails(t *testing.T) {
	batcher := pipeline.New(pipeline.Config{QueueRows: 1, BatchRows: 1, FlushInterval: time.Hour, Workers: 1}, (&recorder{}).flush)
	if err := batcher.Close(); err != nil {
		t.Fatal(err)
	}
	if err := batcher.Add(context.Background(), pipeline.Row("x")); err != pipeline.ErrClosed {
		t.Fatalf("got %v, want ErrClosed", err)
	}
}
