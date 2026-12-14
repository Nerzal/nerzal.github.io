package sqldrivercompat_test

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"fmt"
	"testing"

	problem "nerzal.github.io/interview/api-design/026-sql-driver-compat/problem"
	full "nerzal.github.io/interview/api-design/026-sql-driver-compat/solution_full"
	native "nerzal.github.io/interview/api-design/026-sql-driver-compat/solution_native"
	partial "nerzal.github.io/interview/api-design/026-sql-driver-compat/solution_partial"
)

// A user who wants an *sql.DB, as migration tools and ORMs do, needs a driver.Connector.
const sqlConsumer = `package consumer
import ("database/sql"; d "example.com/drv")
func Use(server d.Server) *sql.DB { return sql.OpenDB(d.NewConnector(server)) }`

// point is a user type that database/sql's default converter rejects because it is an array.
type point [2]int

func (p point) String() string { return fmt.Sprintf("(%d,%d)", p[0], p[1]) }

var errDown = errors.New("server down")

// fakeServer counts protocol round trips.
type fakeServer struct {
	prepares, queries int
	down              bool
}

func (s *fakeServer) Prepare(string) error { s.prepares++; return nil }
func (s *fakeServer) Query(string) error   { s.queries++; return nil }
func (s *fakeServer) Ping() error {
	if s.down {
		return errDown
	}
	return nil
}

// observed is what users of database/sql notice.
type observed struct {
	roundTrips     int  // server calls for one db.QueryContext without arguments
	pingSeesOutage bool // PingContext fails when the server went down after the connection was made
	customParam    bool // a Stringer argument is accepted
}

func (o observed) valid() bool { return o.roundTrips == 1 && o.pingSeesOutage && o.customParam }

func observeDriver(t *testing.T, connector func(*fakeServer) driver.Connector) observed {
	t.Helper()
	ctx := context.Background()
	server := &fakeServer{}
	db := sql.OpenDB(connector(server))
	defer db.Close()
	db.SetMaxOpenConns(1)

	rows, err := db.QueryContext(ctx, "SELECT 1")
	if err != nil {
		t.Fatal(err)
	}
	_ = rows.Close()
	result := observed{roundTrips: server.prepares + server.queries}

	if err := db.PingContext(ctx); err != nil {
		t.Fatal(err)
	}
	server.down = true
	result.pingSeesOutage = db.PingContext(ctx) != nil
	server.down = false

	_, err = db.ExecContext(ctx, "INSERT INTO t VALUES (?)", point{1, 2})
	result.customParam = err == nil
	return result
}

func TestProblemNeedsPrepareForEveryQuery(t *testing.T) {
	got := observeDriver(t, func(s *fakeServer) driver.Connector { return problem.NewConnector(s) })
	if got.roundTrips != 2 || got.pingSeesOutage || got.customParam {
		t.Fatalf("a Prepare-only driver pays a prepare per query, answers Ping from the pool and rejects point, got %+v", got)
	}
}

func TestNativeClientNeedsNoDriverInterfaces(t *testing.T) {
	server := &fakeServer{}
	client := native.New(server)
	if err := client.Query(context.Background(), "SELECT 1", point{1, 2}); err != nil || server.prepares+server.queries != 1 {
		t.Fatalf("one round trip and any argument type, got %v %d", err, server.prepares+server.queries)
	}
	server.down = true
	if err := client.Ping(context.Background()); !errors.Is(err, errDown) {
		t.Fatalf("Ping reaches the server, got %v", err)
	}
}

// Valid means: one round trip per query, Ping notices an outage, custom argument types work, and users get an *sql.DB.
func TestValidFlagsMatchWhatDatabaseSQLUsersSee(t *testing.T) {
	results := map[string]observed{
		"solution_full":    observeDriver(t, func(s *fakeServer) driver.Connector { return full.NewConnector(s) }),
		"solution_partial": observeDriver(t, func(s *fakeServer) driver.Connector { return partial.NewConnector(s) }),
		"solution_native":  {roundTrips: 1, pingSeesOutage: true, customParam: true},
	}
	for directory, valid := range validFlags(t) {
		got := results[directory].valid() && compiles(t, directory, "example.com/drv", sqlConsumer)
		if got != valid {
			t.Errorf("%s: valid=%v but %+v, sql.DB available=%v", directory, valid, results[directory], compiles(t, directory, "example.com/drv", sqlConsumer))
		}
	}
}
