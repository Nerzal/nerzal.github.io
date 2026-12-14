// Package client replaces resty with a plain *http.Client.
package client

import (
	"context"
	"io"
	"net/http"
)

type Client struct{ httpClient *http.Client }

func New() *Client {
	return &Client{httpClient: &http.Client{Transport: &http.Transport{MaxIdleConnsPerHost: 100}}}
}

func (c *Client) HTTPClient() *http.Client { return c.httpClient }

func (c *Client) SetHTTPClient(httpClient *http.Client) { c.httpClient = httpClient }

// Get fetches a URL.
func (c *Client) Get(ctx context.Context, url string) ([]byte, error) {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	response, err := c.httpClient.Do(request)
	if err != nil {
		return nil, err
	}
	defer response.Body.Close()
	return io.ReadAll(response.Body)
}
