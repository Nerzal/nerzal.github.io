package problem

import (
	"io"
	"strings"
	"time"
)

// Database is what Export asks the caller to provide.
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

type db struct{ timeout time.Duration }

func Open() Database { return &db{timeout: time.Second} }

func (d *db) Query(sql string) ([]string, error) { return []string{sql}, nil }
func (d *db) Exec(sql string) error              { return nil }
func (d *db) Prepare(sql string) (int, error)    { return 1, nil }
func (d *db) Begin() error                       { return nil }
func (d *db) Commit() error                      { return nil }
func (d *db) Rollback() error                    { return nil }
func (d *db) Ping() error                        { return nil }
func (d *db) Stats() string                      { return "ok" }
func (d *db) SetTimeout(timeout time.Duration)   { d.timeout = timeout }
func (d *db) Close() error                       { return nil }

func Export(database Database, query string, writer io.Writer) error {
	rows, err := database.Query(query)
	if err != nil {
		return err
	}
	_, err = io.WriteString(writer, strings.Join(rows, "\n"))
	return err
}
