package connectionlifecycle_test

import (
	"errors"
	"testing"

	problem "nerzal.github.io/interview/api-design/023-connection-lifecycle/problem"
	eager "nerzal.github.io/interview/api-design/023-connection-lifecycle/solution_eager"
	immediate "nerzal.github.io/interview/api-design/023-connection-lifecycle/solution_immediate"
	lazy "nerzal.github.io/interview/api-design/023-connection-lifecycle/solution_lazy"
)

// consumer holds the database as an io.Closer, which only works when Close returns error.
const closerConsumer = `package consumer
import ("io"; db "example.com/conn")
func Use(d *db.DB) io.Closer { return d }`

// fakeLink counts how often it is closed.
type fakeLink struct{ closes int }

func (l *fakeLink) Exec(string) error { return nil }
func (l *fakeLink) Close() error      { l.closes++; return nil }

var errDown = errors.New("server down")

// observed is what a caller sees of the lifecycle.
type observed struct {
	openFailsWhenDown bool // Open returns an error while the server is down
	dialsAtOpen       int
	secondCloseOK     bool
	rowsSurviveClose  bool // an open Rows still iterates after DB.Close
	closesAtRowsEnd   int  // link closes after the last Rows is closed
	closesBeforeRows  int  // link closes while a Rows is still open
}

func (o observed) valid() bool {
	return !o.openFailsWhenDown && o.dialsAtOpen == 0 && o.secondCloseOK && o.rowsSurviveClose && o.closesBeforeRows == 0 && o.closesAtRowsEnd == 1
}

// scenario is the same sequence for every library variant, expressed through small adapters.
type scenario struct {
	open  func(dial func(string) (any, error)) (db any, err error)
	query func(db any) (rows any, err error)
	close func(db any) error
	next  func(rows any) bool
	end   func(rows any) error
}

func observe(t *testing.T, s scenario) observed {
	t.Helper()
	var result observed
	_, err := s.open(func(string) (any, error) { return nil, errDown })
	result.openFailsWhenDown = err != nil

	dials := 0
	link := &fakeLink{}
	db, err := s.open(func(string) (any, error) { dials++; return link, nil })
	if err != nil {
		return result
	}
	result.dialsAtOpen = dials
	rows, err := s.query(db)
	if err != nil {
		t.Fatal(err)
	}
	first := s.close(db)
	result.closesBeforeRows = link.closes
	result.rowsSurviveClose = s.next(rows)
	_ = s.end(rows)
	result.closesAtRowsEnd = link.closes
	result.secondCloseOK = first == nil && s.close(db) == nil
	return result
}

func TestProblemPanicsOnSecondClose(t *testing.T) {
	db, _ := problem.Open(func(string) (problem.Link, error) { return &fakeLink{}, nil }, "x")
	db.Close()
	defer func() {
		if recover() == nil {
			t.Fatal("the second Close must panic on the nil link")
		}
	}()
	db.Close()
}

func TestPingConnectsOnDemand(t *testing.T) {
	dials := 0
	db, err := lazy.Open(func(string) (lazy.Link, error) { dials++; return &fakeLink{}, nil }, "x")
	if err != nil || dials != 0 {
		t.Fatalf("Open must not dial, got err=%v dials=%d", err, dials)
	}
	if err := db.Ping(); err != nil || dials != 1 {
		t.Fatalf("Ping dials once, got err=%v dials=%d", err, dials)
	}
	if _, err := lazy.Open(nil, "x"); err == nil {
		t.Fatal("a nil dialer is an argument error that Open can report without the network")
	}
	_ = db.Close()
	if err := db.Ping(); !errors.Is(err, lazy.ErrClosed) {
		t.Fatalf("Ping after Close returns ErrClosed, got %v", err)
	}
}

func TestValidFlagsMatchLifecycleBehaviour(t *testing.T) {
	results := map[string]observed{
		"solution_lazy": observe(t, scenario{
			open: func(dial func(string) (any, error)) (any, error) {
				return lazy.Open(func(a string) (lazy.Link, error) { l, err := dial(a); link, _ := l.(lazy.Link); return link, err }, "x")
			},
			query: func(db any) (any, error) { return db.(*lazy.DB).Query("q") },
			close: func(db any) error { return db.(*lazy.DB).Close() },
			next:  func(rows any) bool { return rows.(*lazy.Rows).Next() },
			end:   func(rows any) error { return rows.(*lazy.Rows).Close() },
		}),
		"solution_eager": observe(t, scenario{
			open: func(dial func(string) (any, error)) (any, error) {
				return eager.Open(func(a string) (eager.Link, error) { l, err := dial(a); link, _ := l.(eager.Link); return link, err }, "x")
			},
			query: func(db any) (any, error) { return db.(*eager.DB).Query("q") },
			close: func(db any) error { return db.(*eager.DB).Close() },
			next:  func(rows any) bool { return rows.(*eager.Rows).Next() },
			end:   func(rows any) error { return rows.(*eager.Rows).Close() },
		}),
		"solution_immediate": observe(t, scenario{
			open: func(dial func(string) (any, error)) (any, error) {
				return immediate.Open(func(a string) (immediate.Link, error) {
					l, err := dial(a)
					link, _ := l.(immediate.Link)
					return link, err
				}, "x")
			},
			query: func(db any) (any, error) { return db.(*immediate.DB).Query("q") },
			close: func(db any) error { return db.(*immediate.DB).Close() },
			next:  func(rows any) bool { return rows.(*immediate.Rows).Next() },
			end:   func(rows any) error { return rows.(*immediate.Rows).Close() },
		}),
	}
	for directory, valid := range validFlags(t) {
		got := results[directory]
		if got.valid() != valid || !compiles(t, directory, "example.com/conn", closerConsumer) {
			t.Errorf("%s: valid=%v but observed %+v", directory, valid, got)
		}
	}
}
