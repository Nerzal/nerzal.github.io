package iterators_test

import (
	"encoding/json"
	"errors"
	"iter"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"nerzal.github.io/interview/api-design/010-iterators/problem"
	"nerzal.github.io/interview/api-design/010-iterators/solution_callback"
	"nerzal.github.io/interview/api-design/010-iterators/solution_rows"
	"nerzal.github.io/interview/api-design/010-iterators/solution_seq"
	"nerzal.github.io/interview/api-design/010-iterators/solution_seqbug"
	"nerzal.github.io/interview/api-design/010-iterators/source"
)

var data = []string{"a", "b", "c", "d", "e"}

// Each design is driven the way its documentation tells callers to use it.
type design struct {
	// firstTwo reads two rows and then stops early.
	firstTwo func() []string
	// readAll reads until the end and returns the rows and the error the caller saw.
	readAll func(failAfter int) ([]string, error)
}

var designs = map[string]design{
	"solution_rows": {
		firstTwo: func() (got []string) {
			rows := solution_rows.NewClient(data, -1).Query("q")
			defer rows.Close()
			for rows.Next() {
				got = append(got, rows.Row())
				if len(got) == 2 {
					break
				}
			}
			return got
		},
		readAll: func(failAfter int) (got []string, err error) {
			rows := solution_rows.NewClient(data, failAfter).Query("q")
			defer rows.Close()
			for rows.Next() {
				got = append(got, rows.Row())
			}
			return got, rows.Err()
		},
	},
	"solution_callback": {
		firstTwo: func() (got []string) {
			_ = solution_callback.NewClient(data, -1).Each("q", func(row string) error {
				got = append(got, row)
				if len(got) == 2 {
					return solution_callback.ErrStop
				}
				return nil
			})
			return got
		},
		readAll: func(failAfter int) (got []string, err error) {
			err = solution_callback.NewClient(data, failAfter).Each("q", func(row string) error {
				got = append(got, row)
				return nil
			})
			return got, err
		},
	},
	"solution_seq": {
		firstTwo: func() (got []string) {
			for row, err := range solution_seq.NewClient(data, -1).All("q") {
				if err != nil {
					return got
				}
				got = append(got, row)
				if len(got) == 2 {
					break
				}
			}
			return got
		},
		readAll: func(failAfter int) (got []string, failure error) {
			for row, err := range solution_seq.NewClient(data, failAfter).All("q") {
				if err != nil {
					return got, err
				}
				got = append(got, row)
			}
			return got, nil
		},
	},
	"solution_seqbug": {
		firstTwo: func() (got []string) {
			for row, err := range solution_seqbug.NewClient(data, -1).All("q") {
				if err != nil {
					return got
				}
				got = append(got, row)
				if len(got) == 2 {
					break
				}
			}
			return got
		},
		readAll: func(failAfter int) (got []string, failure error) {
			for row, err := range solution_seqbug.NewClient(data, failAfter).All("q") {
				if err != nil {
					return got, err
				}
				got = append(got, row)
			}
			return got, nil
		},
	},
}

func panics(run func()) (panicked bool) {
	defer func() { panicked = recover() != nil }()
	run()
	return false
}

// works = early exit and failure both behave, nothing panics and no cursor is left open.
func works(name string) bool {
	candidate := designs[name]
	before := source.OpenCursors()
	var early []string
	var rows []string
	var failure error
	if panics(func() { early = candidate.firstTwo() }) || panics(func() { rows, failure = candidate.readAll(3) }) {
		return false
	}
	return slices.Equal(early, []string{"a", "b"}) && slices.Equal(rows, []string{"a", "b", "c"}) &&
		errors.Is(failure, source.ErrBroken) && source.OpenCursors() == before
}

func TestValidFlagsMatchBehaviour(t *testing.T) {
	raw, err := os.ReadFile("exercise.json")
	if err != nil {
		t.Fatal(err)
	}
	var content struct {
		Steps []struct {
			Choices []struct {
				Valid bool   `json:"valid"`
				File  string `json:"file"`
			} `json:"choices"`
		} `json:"steps"`
	}
	if err := json.Unmarshal(raw, &content); err != nil {
		t.Fatal(err)
	}
	for _, current := range content.Steps {
		for _, item := range current.Choices {
			directory := filepath.Dir(item.File)
			if got := works(directory); got != item.Valid {
				t.Errorf("%s: valid=%v but works=%v", directory, item.Valid, got)
			}
		}
	}
}

func TestProblemLeaksAndHidesErrors(t *testing.T) {
	before := source.OpenCursors()
	rows := problem.NewClient(data, 3).Query("q")
	count := 0
	for rows.Next() {
		count++
	}
	if count != 3 || source.OpenCursors() != before+1 {
		t.Fatalf("read %d rows, open cursors %d (before %d): the cursor must still be open", count, source.OpenCursors(), before)
	}
	if !errors.Is(rows.Err(), source.ErrBroken) {
		t.Fatal("Err reports the failure, but only if the caller remembers to ask")
	}
	_ = rows.Close()
}

func TestRowsStyleStillLeaksWhenCallerBreaksWithoutClose(t *testing.T) {
	before := source.OpenCursors()
	rows := solution_rows.NewClient(data, -1).Query("q")
	rows.Next()
	if source.OpenCursors() != before+1 {
		t.Fatal("breaking out without Close leaves the cursor open")
	}
	_ = rows.Close()
	_ = rows.Close()
	if source.OpenCursors() != before {
		t.Fatal("Close must release it and be idempotent")
	}
}

func TestSeqNeedsNoCleanupFromTheCaller(t *testing.T) {
	before := source.OpenCursors()
	for range solution_seq.NewClient(data, -1).All("q") {
		break
	}
	if source.OpenCursors() != before {
		t.Fatal("break must release the cursor")
	}
	rowsSeen, failure := 0, error(nil)
	for _, err := range solution_seq.NewClient(data, 2).All("q") {
		if err != nil {
			failure = err
			continue
		}
		rowsSeen++
	}
	if rowsSeen != 2 || !errors.Is(failure, source.ErrBroken) {
		t.Fatalf("rows=%d failure=%v: the error arrives as the last pair", rowsSeen, failure)
	}
}

func TestPullNeedsStop(t *testing.T) {
	before := source.OpenCursors()
	next, stop := iter.Pull2(solution_seq.NewClient(data, -1).All("q"))
	if _, _, ok := next(); !ok || source.OpenCursors() != before+1 {
		t.Fatal("pulling one row keeps the cursor open")
	}
	stop()
	if source.OpenCursors() != before {
		t.Fatal("stop must end the iterator and run its deferred Close")
	}
}

func TestBuggySeqPanicsAndLeaks(t *testing.T) {
	before := source.OpenCursors()
	if !panics(func() {
		for range solution_seqbug.NewClient(data, -1).All("q") {
			break
		}
	}) {
		t.Fatal("calling yield after it returned false must panic")
	}
	if source.OpenCursors() != before+1 {
		t.Fatalf("the cursor leaked: open=%d, before=%d", source.OpenCursors(), before)
	}
}
