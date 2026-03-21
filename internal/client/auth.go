package client

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"
)

type tokenResponse struct {
	AccessToken string `json:"access_token"`
	ExpiresIn   int    `json:"expires_in"`
	TokenType   string `json:"token_type"`
}

type tokenCache struct {
	mu      sync.Mutex
	token   string
	expiry  time.Time
}

func (tc *tokenCache) isValid() bool {
	// Refresh 60 seconds before actual expiry as a safety buffer
	return tc.token != "" && time.Now().Before(tc.expiry.Add(-60*time.Second))
}

func (c *ISCClient) fetchToken(ctx context.Context) error {
	c.tokenCache.mu.Lock()
	defer c.tokenCache.mu.Unlock()

	// Double-check inside the lock to avoid thundering herd
	if c.tokenCache.isValid() {
		return nil
	}

	form := url.Values{}
	form.Set("grant_type", "client_credentials")
	form.Set("client_id", c.ClientID)
	form.Set("client_secret", c.ClientSecret)

	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodPost,
		c.BaseURL+"/oauth/token",
		strings.NewReader(form.Encode()),
	)
	if err != nil {
		return fmt.Errorf("building token request: %w", err)
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return fmt.Errorf("token request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("token endpoint returned HTTP %d", resp.StatusCode)
	}

	var tr tokenResponse
	if err := json.NewDecoder(resp.Body).Decode(&tr); err != nil {
		return fmt.Errorf("decoding token response: %w", err)
	}

	c.tokenCache.token = tr.AccessToken
	c.tokenCache.expiry = time.Now().Add(time.Duration(tr.ExpiresIn) * time.Second)
	return nil
}

func (c *ISCClient) getToken(ctx context.Context) (string, error) {
	if !c.tokenCache.isValid() {
		if err := c.fetchToken(ctx); err != nil {
			return "", err
		}
	}
	return c.tokenCache.token, nil
}