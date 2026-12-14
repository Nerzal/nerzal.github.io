// Package drv is a native client that does not use database/sql.
package drv

import "context"

// Server is the wire protocol of the database.
type Server interface {
	Prepare(sql string) error
	Query(sql string) error
	Ping() error
}

type Client struct{ server Server }

func New(server Server) *Client { return &Client{server: server} }

// Query sends sql in one round trip. Arguments may be of any type the client encodes.
func (c *Client) Query(ctx context.Context, sql string, args ...any) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	return c.server.Query(sql)
}

func (c *Client) Ping(context.Context) error { return c.server.Ping() }
