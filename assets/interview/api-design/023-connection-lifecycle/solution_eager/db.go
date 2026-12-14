// Package conn is a database client that owns one connection.
package conn

import (
	"errors"
	"sync"
)

var ErrClosed = errors.New("conn: database is closed")

// Link is one network connection.
type Link interface {
	Exec(sql string) error
	Close() error
}

type Dialer func(addr string) (Link, error)

type DB struct {
	dial   Dialer
	addr   string
	mu     sync.Mutex
	link   Link
	closed bool
	open   int
}

// Open validates its arguments. It dials at once and fails if the server is down.
func Open(dial Dialer, addr string) (*DB, error) {
	if dial == nil || addr == "" {
		return nil, errors.New("conn: dialer and address are required")
	}
	d := &DB{dial: dial, addr: addr}
	link, err := dial(addr)
	if err != nil {
		return nil, err
	}
	d.link = link
	return d, nil
}

// acquire returns the link and counts the caller as in flight.
func (d *DB) acquire() (Link, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.closed {
		return nil, ErrClosed
	}
	if d.link == nil {
		link, err := d.dial(d.addr)
		if err != nil {
			return nil, err
		}
		d.link = link
	}
	d.open++
	return d.link, nil
}

func (d *DB) release() error {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.open--
	if d.closed && d.open == 0 && d.link != nil {
		link := d.link
		d.link = nil
		return link.Close()
	}
	return nil
}

// Ping connects if needed and checks that the server answers.
func (d *DB) Ping() error {
	link, err := d.acquire()
	if err != nil {
		return err
	}
	pingErr := link.Exec("ping")
	return errors.Join(pingErr, d.release())
}

func (d *DB) Query(sql string) (*Rows, error) {
	link, err := d.acquire()
	if err != nil {
		return nil, err
	}
	if err := link.Exec(sql); err != nil {
		return nil, errors.Join(err, d.release())
	}
	return &Rows{db: d, link: link}, nil
}

// Close is idempotent. Rows that are still open finish, and the link closes after the last one.
func (d *DB) Close() error {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.closed {
		return nil
	}
	d.closed = true
	if d.open == 0 && d.link != nil {
		link := d.link
		d.link = nil
		return link.Close()
	}
	return nil
}

type Rows struct {
	db   *DB
	link Link
	done bool
}

func (r *Rows) Next() bool {
	if r.done {
		return false
	}
	return r.link.Exec("next") == nil
}

// Close ends the iteration and is safe to call twice.
func (r *Rows) Close() error {
	if r.done {
		return nil
	}
	r.done = true
	return r.db.release()
}
