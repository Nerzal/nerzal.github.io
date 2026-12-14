// Package stats is a database client that counts its work.
package stats

// Stats are the counters of one client.
type Stats struct {
	Requests int
	Errors   int
	InFlight int
}

type Client struct {
	// Stats is updated by the client. Callers read it for dashboards.
	Stats *Stats
}

func New() *Client { return &Client{Stats: &Stats{}} }

// Do simulates one request.
func (c *Client) Do(fail bool) {
	c.Stats.InFlight++
	defer func() { c.Stats.InFlight-- }()
	c.Stats.Requests++
	if fail {
		c.Stats.Errors++
	}
}
