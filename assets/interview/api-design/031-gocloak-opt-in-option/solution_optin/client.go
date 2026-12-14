// Package client models the response path of gocloak's HTTP layer on top of net/http.
package client

import (
	"context"
	"fmt"
	"io"
	"net/http"
)

const bodyLimit = 100 << 20

// Client has what users attach to the response path: a transport they configure, hooks that see every response and a debug log.
type Client struct {
	transport  *http.Transport
	hooks      []func(*http.Response, []byte)
	debug      func(string)
	directRead bool
}

// Option configures a Client.
type Option func(*Client)

// WithDirectBodyRead reads response bodies into one pre-sized buffer. Hooks and body logging are skipped for those calls.
func WithDirectBodyRead() Option { return func(c *Client) { c.directRead = true } }

func New(options ...Option) *Client {
	c := &Client{transport: &http.Transport{MaxIdleConnsPerHost: 100}}
	for _, option := range options {
		option(c)
	}
	return c
}

// Transport returns the concrete transport, so users can set TLS, proxy and pool options.
func (c *Client) Transport() *http.Transport { return c.transport }

// Get fetches a URL and returns the body.
func (c *Client) Get(ctx context.Context, url string) ([]byte, error) {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	response, err := (&http.Client{Transport: c.transport}).Do(request)
	if err != nil {
		return nil, err
	}
	defer response.Body.Close()
	if c.directRead {
		return readDirect(response)
	}
	body, err := readInChunks(response.Body)
	if err != nil {
		return nil, err
	}
	c.afterResponse(response, body)
	return body, nil
}

// OnAfterResponse registers a hook that runs for every response, for tracing or metrics.
func (c *Client) OnAfterResponse(hook func(response *http.Response, body []byte)) {
	c.hooks = append(c.hooks, hook)
}

// SetDebug logs every response body.
func (c *Client) SetDebug(log func(string)) { c.debug = log }

// readInChunks reads like resty with a body limit: 512 bytes at a time, appended to a growing slice.
func readInChunks(reader io.Reader) ([]byte, error) {
	var body []byte
	chunk := make([]byte, 512)
	for {
		count, err := reader.Read(chunk)
		body = append(body, chunk[:count]...)
		if len(body) > bodyLimit {
			return nil, fmt.Errorf("response body exceeds %d bytes", bodyLimit)
		}
		if err == io.EOF {
			return body, nil
		}
		if err != nil {
			return nil, err
		}
	}
}

// readDirect allocates one buffer sized from Content-Length, trusted only up to the limit.
func readDirect(response *http.Response) ([]byte, error) {
	if response.ContentLength < 0 || response.ContentLength > bodyLimit {
		return readInChunks(response.Body)
	}
	body := make([]byte, response.ContentLength+1)
	count, err := io.ReadFull(response.Body, body)
	if err == io.ErrUnexpectedEOF || err == io.EOF {
		return body[:count], nil
	}
	if err != nil {
		return nil, err
	}
	rest, err := readInChunks(response.Body)
	return append(body, rest...), err
}

// afterResponse is the part of resty's response middleware that gocloak users rely on.
func (c *Client) afterResponse(response *http.Response, body []byte) {
	for _, hook := range c.hooks {
		hook(response, body)
	}
	if c.debug != nil {
		c.debug(string(body))
	}
}
