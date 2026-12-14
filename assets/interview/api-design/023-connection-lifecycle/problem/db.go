// Package conn is a database client that owns one connection.
package conn

// Link is one network connection.
type Link interface {
	Exec(sql string) error
	Close() error
}

type Dialer func(addr string) (Link, error)

type DB struct{ link Link }

// Open connects to addr.
func Open(dial Dialer, addr string) (*DB, error) {
	link, err := dial(addr)
	if err != nil {
		return nil, err
	}
	return &DB{link: link}, nil
}

func (d *DB) Query(sql string) (*Rows, error) {
	if err := d.link.Exec(sql); err != nil {
		return nil, err
	}
	return &Rows{db: d}, nil
}

// Close releases the connection.
func (d *DB) Close() {
	d.link.Close()
	d.link = nil
}

type Rows struct{ db *DB }

func (r *Rows) Next() bool   { return r.db.link.Exec("next") == nil }
func (r *Rows) Close() error { return nil }
