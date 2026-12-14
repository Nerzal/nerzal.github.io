package db

import "errors"

var ErrNoAddr = errors.New("db: empty address")

type Conn struct{ addr string }

// open a connection
func Open(addr string) (*Conn, error) {
	if addr == "" {
		return nil, ErrNoAddr
	}
	return &Conn{addr: addr}, nil
}

func (c *Conn) Addr() string { return c.addr }

// This is deprecated, use Open.
func Connect(addr string) *Conn {
	conn, _ := Open(addr)
	return conn
}
