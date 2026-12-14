// Package client replaces resty with a fasthttp-style client: pooled request and response objects, no http.RoundTripper.
package client

import "context"

// Request and Response model fasthttp's pooled types, which are not *http.Request and *http.Response.
type Request struct{ URI string }

type Response struct{ Body []byte }

// FastClient has a Do method but no RoundTrip(*http.Request): wrappers for tracing, proxies and TLS settings of net/http do not fit.
type FastClient struct {
	do func(*Request, *Response) error
}

func (f *FastClient) Do(request *Request, response *Response) error { return f.do(request, response) }

type Client struct{ fast *FastClient }

func New() *Client {
	return &Client{fast: &FastClient{do: func(*Request, *Response) error { return nil }}}
}

func (c *Client) FastClient() *FastClient { return c.fast }

// Get fetches a URL.
func (c *Client) Get(_ context.Context, url string) ([]byte, error) {
	response := &Response{}
	err := c.fast.Do(&Request{URI: url}, response)
	return response.Body, err
}
