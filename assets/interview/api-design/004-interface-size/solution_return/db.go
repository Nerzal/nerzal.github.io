package solution_return

import (
	"io"
	"strings"
	"time"
)

type Querier interface {
	Query(sql string) ([]string, error)
}

// Database is frozen: adding a method would break every caller that implements it.
type Database interface {
	Query(sql string) ([]string, error)
	Exec(sql string) error
	Prepare(sql string) (int, error)
	Begin() error
	Commit() error
	Rollback() error
	Ping() error
	Stats() string
	SetTimeout(timeout time.Duration)
	Close() error
}

type DB struct{ timeout time.Duration }

func Open() *DB { return &DB{timeout: time.Second} }

func (d *DB) Query(sql string) ([]string, error) { return []string{sql}, nil }
func (d *DB) Exec(sql string) error              { return nil }
func (d *DB) Prepare(sql string) (int, error)    { return 1, nil }
func (d *DB) Begin() error                       { return nil }
func (d *DB) Commit() error                      { return nil }
func (d *DB) Rollback() error                    { return nil }
func (d *DB) Ping() error                        { return nil }
func (d *DB) Stats() string                      { return "ok" }
func (d *DB) SetTimeout(timeout time.Duration)   { d.timeout = timeout }
func (d *DB) Close() error                       { return nil }

func Export(source Querier, query string, writer io.Writer) error {
	rows, err := source.Query(query)
	if err != nil {
		return err
	}
	_, err = io.WriteString(writer, strings.Join(rows, "\n"))
	return err
}
