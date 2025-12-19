package gohttplib

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"
)

type Client struct {
	httpClient  *http.Client
	Baseurl     string
	BearerToken string
	Headers     map[string]string
}

// buildURL constructs the full URL by replacing placeholders with actual values.
func (c *Client) buildURL(endpoint string, params ...interface{}) string {
	return c.Baseurl + fmt.Sprintf(endpoint, params...)
}

// buildURLWithQuery constructs the full URL with path parameters and query parameters.
func (c *Client) buildURLWithQuery(endpoint string, queryParams map[string]string, params ...interface{}) string {
	baseURL := c.buildURL(endpoint, params...)

	// Create query string
	query := url.Values{}
	for key, value := range queryParams {
		query.Add(key, value)
	}

	return baseURL + "?" + query.Encode()
}

func NewClient(base string, opts ...Option) *Client {
	c := &Client{
		httpClient:  &http.Client{Timeout: time.Second * 5},
		Baseurl:     base,
		BearerToken: "",
		Headers: map[string]string{
			"X-Custom-Header":  "CustomValue",
			"X-Client-Version": "1.0.0",
			"Cache-Control":    "no-cache",
		},
	}

	for _, o := range opts {
		o(c)
	}

	return c
}

// Get sends a GET request with Bearer token if provided.
func (c *Client) Get(endpoint string) ([]byte, error) {
	fullURL := c.Baseurl + endpoint
	req, err := http.NewRequest(http.MethodGet, fullURL, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create GET request: %w", err)
	}

	// Add Bearer token if it exists
	if c.BearerToken != "" {
		req.Header.Set("Authorization", "Bearer "+c.BearerToken)
	}

	for key, value := range c.Headers {
		req.Header.Set(key, value)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to make GET request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("received non-200 response code: %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}

	return body, nil
}

// GetWithParams sends a GET request with path parameters.
func (c *Client) GetWithParams(endpoint string, params ...interface{}) ([]byte, http.Header, error) {
	fullURL := c.buildURL(endpoint, params...)
	req, err := http.NewRequest(http.MethodGet, fullURL, nil)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to create GET request: %w", err)
	}

	// Add Bearer token if present
	if c.BearerToken != "" {
		req.Header.Set("Authorization", "Bearer "+c.BearerToken)
	}

	// Add custom headers
	for key, value := range c.Headers {
		req.Header.Set(key, value)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to make GET request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, nil, fmt.Errorf("received non-200 response code: %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to read response body: %w", err)
	}

	return body, resp.Header, nil
}

// GetWithQuery sends a GET request with path and query parameters.
func (c *Client) GetWithQuery(endpoint string, queryParams map[string]string, params ...interface{}) ([]byte, http.Header, error) {
	fullURL := c.buildURLWithQuery(endpoint, queryParams, params...)
	req, err := http.NewRequest(http.MethodGet, fullURL, nil)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to create GET request: %w", err)
	}

	// Add Bearer token if present
	if c.BearerToken != "" {
		req.Header.Set("Authorization", "Bearer "+c.BearerToken)
	}

	// Add custom headers
	for key, value := range c.Headers {
		req.Header.Set(key, value)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to make GET request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, nil, fmt.Errorf("received non-200 response code: %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to read response body: %w", err)
	}

	return body, resp.Header, nil
}

func (c *Client) Post(endpoint string, data interface{}) ([]byte, error) {
	fullURL := c.Baseurl + endpoint
	jsonData, err := json.Marshal(data)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request data: %w", err)
	}

	req, err := http.NewRequest(http.MethodPost, fullURL, bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, fmt.Errorf("failed to create POST request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	if c.BearerToken != "" {
		req.Header.Set("Authorization", "Bearer "+c.BearerToken)
	}
	for key, value := range c.Headers {
		req.Header.Set(key, value)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to make POST request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusCreated && resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("received non-200/201 response code: %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}

	return body, nil
}

// Put sends a PUT request with a JSON payload to the specified endpoint.
func (c *Client) Put(endpoint string, data interface{}) ([]byte, error) {
	fullURL := c.Baseurl + endpoint

	// Convert data to JSON
	jsonData, err := json.Marshal(data)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request data: %w", err)
	}

	req, err := http.NewRequest(http.MethodPut, fullURL, bytes.NewBuffer(jsonData))
	// req, err := c.Put(fullURL, jsonData)
	if err != nil {
		return nil, fmt.Errorf("failed to create PUT request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	if c.BearerToken != "" {
		req.Header.Set("Authorization", "Bearer "+c.BearerToken)
	}
	for key, value := range c.Headers {
		req.Header.Set(key, value)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to make PUT request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("received non-200 response code: %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}

	return body, nil
}

// Delete sends a DELETE request to the specified endpoint.
func (c *Client) Delete(endpoint string) error {
	fullURL := c.Baseurl + endpoint

	req, err := http.NewRequest(http.MethodDelete, fullURL, nil)
	if err != nil {
		return fmt.Errorf("failed to create DELETE request: %w", err)
	}
	if c.BearerToken != "" {
		req.Header.Set("Authorization", "Bearer "+c.BearerToken)
	}
	for key, value := range c.Headers {
		req.Header.Set(key, value)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("failed to make DELETE request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusNoContent {
		return fmt.Errorf("received non-200/204 response code: %d", resp.StatusCode)
	}

	return nil
}
