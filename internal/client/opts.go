package gohttplib

import "time"

type Option func(*Client)

func WithTimeOut(d time.Duration) Option {
	return func(c *Client) { c.httpClient.Timeout = d }
}

func WithBearerToken(BearerToken string) Option {
	return func(c *Client) { c.BearerToken = BearerToken }
}

func WithHeaders(headers map[string]string) Option {

	return func(c *Client) { c.Headers = headers }
}
