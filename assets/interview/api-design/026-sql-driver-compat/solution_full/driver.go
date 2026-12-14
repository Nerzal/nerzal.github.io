// Package drv is a database/sql driver for a small database.
package drv

import (
	"context"
	"database/sql/driver"
	"errors"
	"fmt"
	"io"
)

// Server is the wire protocol of the database.
type Server interface {
	Prepare(sql string) error
	Query(sql string) error
	Ping() error
}

type driverStub struct{}

func (driverStub) Open(string) (driver.Conn, error) { return nil, errors.New("drv: use a connector") }

type connector struct{ server Server }

func NewConnector(server Server) driver.Connector { return connector{server} }

func (c connector) Connect(context.Context) (driver.Conn, error) { return &conn{c.server}, nil }
func (c connector) Driver() driver.Driver                        { return driverStub{} }

type conn struct{ server Server }

func (c *conn) Prepare(sql string) (driver.Stmt, error) {
	if err := c.server.Prepare(sql); err != nil {
		return nil, err
	}
	return &stmt{c.server, sql}, nil
}

func (c *conn) Close() error { return nil }

func (c *conn) Begin() (driver.Tx, error) { return nil, errors.ErrUnsupported }

func (c *conn) QueryContext(ctx context.Context, sql string, _ []driver.NamedValue) (driver.Rows, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if err := c.server.Query(sql); err != nil {
		return nil, err
	}
	return &rows{}, nil
}

func (c *conn) ExecContext(ctx context.Context, sql string, _ []driver.NamedValue) (driver.Result, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return driver.RowsAffected(0), c.server.Query(sql)
}

func (c *conn) Ping(context.Context) error { return c.server.Ping() }

// CheckNamedValue accepts types that print themselves. Types database/sql already understands, such as time.Time,
// and everything else keep the default conversion.
func (c *conn) CheckNamedValue(value *driver.NamedValue) error {
	if driver.IsValue(value.Value) {
		return driver.ErrSkip
	}
	if text, ok := value.Value.(fmt.Stringer); ok {
		value.Value = text.String()
		return nil
	}
	return driver.ErrSkip
}

type stmt struct {
	server Server
	sql    string
}

func (s *stmt) Close() error  { return nil }
func (s *stmt) NumInput() int { return -1 }
func (s *stmt) Exec([]driver.Value) (driver.Result, error) {
	return driver.RowsAffected(0), s.server.Query(s.sql)
}
func (s *stmt) Query([]driver.Value) (driver.Rows, error) {
	if err := s.server.Query(s.sql); err != nil {
		return nil, err
	}
	return &rows{}, nil
}

type rows struct{ done bool }

func (r *rows) Columns() []string { return []string{"n"} }
func (r *rows) Close() error      { return nil }
func (r *rows) Next(dest []driver.Value) error {
	if r.done {
		return io.EOF
	}
	dest[0], r.done = int64(1), true
	return nil
}
