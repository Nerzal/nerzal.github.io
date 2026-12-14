// Package client keeps the resty-based layer unchanged: the measured gain of the alternatives is within noise.
package client

import (
	"context"
	"io"
	"net/http"
)

// Resty models the part of resty.Client that gocloak users reach through RestyClient().
type Resty struct {
	httpClient *http.Client
	transport  *http.Transport
}

// NewResty builds a client with a pooled *http.Transport.
func NewResty() *Resty {
	transport := &http.Transport{MaxIdleConnsPerHost: 100}
	return &Resty{httpClient: &http.Client{Transport: transport}, transport: transport}
}

// Transport returns the concrete transport for TLS, proxy and pool settings.
func (r *Resty) Transport() *http.Transport { return r.transport }

// SetTransport replaces the round tripper, for tracing or test doubles.
func (r *Resty) SetTransport(next http.RoundTripper) { r.httpClient.Transport = next }

// Client is gocloak's entry point: it keeps the resty client reachable.
type Client struct{ resty *Resty }

func New() *Client { return &Client{resty: NewResty()} }

func (c *Client) RestyClient() *Resty { return c.resty }

func (c *Client) SetRestyClient(resty *Resty) { c.resty = resty }

// Get fetches a URL.
func (c *Client) Get(ctx context.Context, url string) ([]byte, error) {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	response, err := c.resty.httpClient.Do(request)
	if err != nil {
		return nil, err
	}
	defer response.Body.Close()
	return io.ReadAll(response.Body)
}
