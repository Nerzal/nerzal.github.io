package batchapi_test

import (
	"errors"
	"slices"
	"testing"

	problem "nerzal.github.io/interview/api-design/021-batch-api/problem"
	batch "nerzal.github.io/interview/api-design/021-batch-api/solution_batch"
	slice "nerzal.github.io/interview/api-design/021-batch-api/solution_slice"
	writer "nerzal.github.io/interview/api-design/021-batch-api/solution_writer"
)

const (
	rowCount = 10
	failID   = 7
	limit    = 3
)

var errRejected = errors.New("rejected")

// fakeServer stores rows in order, fails at failID and records every request size.
type fakeServer[R any] struct {
	id       func(R) int
	requests []int
}

func (s *fakeServer[R]) Insert(rows []R) (int, error) {
	s.requests = append(s.requests, len(rows))
	for index, row := range rows {
		if s.id(row) == failID {
			return index, errRejected
		}
	}
	return len(rows), nil
}

func (s *fakeServer[R]) largest() int { return slices.Max(append([]int{0}, s.requests...)) }

// outcome is what a caller can observe: the biggest request that left the library and the row index it was told about (-1 if none).
type outcome struct{ largestRequest, failedIndex int }

func (o outcome) valid() bool { return o.largestRequest <= limit && o.failedIndex == failID }

func indexOf[E error](err error, index func(E) int) int {
	var target E
	if errors.As(err, &target) {
		return index(target)
	}
	return -1
}

func runBatch() outcome {
	server := &fakeServer[batch.Row]{id: func(r batch.Row) int { return r.ID }}
	b := batch.New(server).NewBatch(limit)
	var err error
	for id := 0; id < rowCount && err == nil; id++ {
		err = b.Append(batch.Row{ID: id})
	}
	return outcome{server.largest(), indexOf(err, func(e *batch.BatchError) int { return e.Index })}
}

func runWriter() outcome {
	server := &fakeServer[writer.Row]{id: func(r writer.Row) int { return r.ID }}
	w := writer.New(server).NewWriter(limit)
	var err error
	for id := 0; id < rowCount && err == nil; id++ {
		err = w.Write(writer.Row{ID: id})
	}
	return outcome{server.largest(), indexOf(err, func(e *writer.BatchError) int { return e.Index })}
}

func runSlice() outcome {
	server := &fakeServer[slice.Row]{id: func(r slice.Row) int { return r.ID }}
	rows := make([]slice.Row, rowCount)
	for id := range rows {
		rows[id].ID = id
	}
	err := slice.New(server).InsertMany(rows)
	return outcome{server.largest(), indexOf(err, func(e *slice.BatchError) int { return e.Index })}
}

func TestProblemHidesTheRowAndSendsEverythingAtOnce(t *testing.T) {
	server := &fakeServer[problem.Row]{id: func(r problem.Row) int { return r.ID }}
	rows := make([]problem.Row, rowCount)
	for id := range rows {
		rows[id].ID = id
	}
	err := problem.New(server).InsertMany(rows)
	if err == nil || errors.Is(err, errRejected) || server.largest() != rowCount {
		t.Fatalf("want an opaque error and one request of %d rows, got %v / %d", rowCount, err, server.largest())
	}
}

func TestBatchAndWriterWrapTheServerError(t *testing.T) {
	server := &fakeServer[batch.Row]{id: func(r batch.Row) int { return r.ID }}
	b := batch.New(server).NewBatch(limit)
	var err error
	for id := 0; id < rowCount && err == nil; id++ {
		err = b.Append(batch.Row{ID: id})
	}
	if !errors.Is(err, errRejected) {
		t.Fatalf("errors.Is must reach the server error, got %v", err)
	}
}

func TestWriterCloseFlushesTheLastPartialRequest(t *testing.T) {
	server := &fakeServer[writer.Row]{id: func(r writer.Row) int { return r.ID }}
	w := writer.New(server).NewWriter(limit)
	for id := 0; id < 4; id++ {
		if err := w.Write(writer.Row{ID: id}); err != nil {
			t.Fatal(err)
		}
	}
	if len(server.requests) != 1 {
		t.Fatalf("only the full request is sent before Close, got %v", server.requests)
	}
	if err := w.Close(); err != nil || len(server.requests) != 2 {
		t.Fatalf("Close must send the remaining row, got %v %v", err, server.requests)
	}
}

// Valid means: requests stay at or below the limit and the failed row is named.
func TestValidFlagsMatchBoundedRequestsAndNamedRows(t *testing.T) {
	results := map[string]outcome{"solution_batch": runBatch(), "solution_writer": runWriter(), "solution_slice": runSlice()}
	for directory, valid := range validFlags(t) {
		if got := results[directory]; got.valid() != valid {
			t.Errorf("%s: valid=%v but outcome is %+v", directory, valid, got)
		}
	}
}
