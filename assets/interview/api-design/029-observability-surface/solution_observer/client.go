// Package stats is a database client that reports its work to an observer.
package stats

// Event describes one finished request. Fields may be added in minor releases.
type Event struct {
	Failed bool
}

// Observer is called synchronously after each request, possibly from many goroutines at once.
// It must be fast and must not panic.
type Observer func(Event)

type Option func(*Client)

func WithObserver(observer Observer) Option { return func(c *Client) { c.observer = observer } }

type Client struct{ observer Observer }

func New(options ...Option) *Client {
	c := &Client{}
	for _, option := range options {
		option(c)
	}
	return c
}

// Do simulates one request.
func (c *Client) Do(fail bool) {
	if c.observer != nil {
		c.observer(Event{Failed: fail})
	}
}
