package client

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

const apiVersion = "v2024"

type ISCClient struct {
	BaseURL      string
	ClientID     string
	ClientSecret string
	HTTPClient   *http.Client
	tokenCache   tokenCache
}

func NewISCClient(baseURL, clientID, clientSecret string) *ISCClient {
	return &ISCClient{
		BaseURL:      baseURL,
		ClientID:     clientID,
		ClientSecret: clientSecret,
		HTTPClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

// doRequest is the single HTTP execution method used by all CRUD helpers
func (c *ISCClient) doRequest(ctx context.Context, method, path string, body interface{}) ([]byte, int, error) {
	token, err := c.getToken(ctx)
	if err != nil {
		return nil, 0, fmt.Errorf("authentication error: %w", err)
	}

	var bodyReader io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return nil, 0, fmt.Errorf("marshalling request body: %w", err)
		}
		bodyReader = bytes.NewReader(b)
	}

	fullURL := fmt.Sprintf("%s/%s%s", c.BaseURL, apiVersion, path)
	req, err := http.NewRequestWithContext(ctx, method, fullURL, bodyReader)
	if err != nil {
		return nil, 0, fmt.Errorf("building request: %w", err)
	}

	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return nil, 0, fmt.Errorf("executing request: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, resp.StatusCode, fmt.Errorf("reading response body: %w", err)
	}

	return respBody, resp.StatusCode, nil
}

// Get performs a GET request and decodes the response into result
func (c *ISCClient) Get(ctx context.Context, path string, result interface{}) error {
	body, status, err := c.doRequest(ctx, http.MethodGet, path, nil)
	if err != nil {
		return err
	}
	if status == http.StatusNotFound {
		return &NotFoundError{Path: path}
	}
	if status >= 400 {
		return fmt.Errorf("GET %s returned HTTP %d: %s", path, status, string(body))
	}
	return json.Unmarshal(body, result)
}

// Post performs a POST request, decodes the response into result
func (c *ISCClient) Post(ctx context.Context, path string, payload interface{}, result interface{}) error {
	body, status, err := c.doRequest(ctx, http.MethodPost, path, payload)
	if err != nil {
		return err
	}
	if status >= 400 {
		return fmt.Errorf("POST %s returned HTTP %d: %s", path, status, string(body))
	}
	return json.Unmarshal(body, result)
}

// Patch performs a PATCH request, decodes the response into result
func (c *ISCClient) Patch(ctx context.Context, path string, payload interface{}, result interface{}) error {
	body, status, err := c.doRequest(ctx, http.MethodPatch, path, payload)
	if err != nil {
		return err
	}
	if status >= 400 {
		return fmt.Errorf("PATCH %s returned HTTP %d: %s", path, status, string(body))
	}
	return json.Unmarshal(body, result)
}

// Delete performs a DELETE request
func (c *ISCClient) Delete(ctx context.Context, path string) error {
	_, status, err := c.doRequest(ctx, http.MethodDelete, path, nil)
	if err != nil {
		return err
	}
	if status == http.StatusNotFound {
		return nil // Already gone — idempotent
	}
	if status >= 400 {
		return fmt.Errorf("DELETE %s returned HTTP %d", path, status)
	}
	return nil
}

// NotFoundError allows callers to detect 404s specifically and remove from state
type NotFoundError struct{ Path string }

func (e *NotFoundError) Error() string {
	return fmt.Sprintf("resource not found: %s", e.Path)
}