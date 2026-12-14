// Package db opens connections to a database server.
//
// Call [Open] with the server address, use the [Conn], and close it when done.
package db

import "errors"

// ErrNoAddr is returned by [Open] when the address is empty.
var ErrNoAddr = errors.New("db: empty address")

// Conn is a connection to one server. It is not safe for concurrent use.
type Conn struct{ addr string }

// Open connects to the server at addr, for example "localhost:5432".
// It returns [ErrNoAddr] if addr is empty.
func Open(addr string) (*Conn, error) {
	if addr == "" {
		return nil, ErrNoAddr
	}
	return &Conn{addr: addr}, nil
}

// Addr returns the address the connection was opened with.
func (c *Conn) Addr() string { return c.addr }

// Deprecated: use [Open], which reports an empty address as an error.
func Connect(addr string) *Conn {
	conn, _ := Open(addr)
	return conn
}
