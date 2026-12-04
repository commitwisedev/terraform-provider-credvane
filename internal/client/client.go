// Package client is a small HTTP client for Credvane's versioned admin API (/api/v1/admin), authenticated with an
// admin API key. It is intentionally hand-written and narrow; it can later be replaced by one generated from the
// admin-v1 OpenAPI document.
package client

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// Client talks to one Credvane server as one admin API key.
type Client struct {
	baseURL string
	apiKey  string
	http    *http.Client
}

// New returns a client for baseURL (e.g. https://credvane.example.com) authenticating with apiKey (cat_...).
func New(baseURL, apiKey string) *Client {
	return &Client{
		baseURL: strings.TrimRight(baseURL, "/"),
		apiKey:  apiKey,
		http:    &http.Client{Timeout: 30 * time.Second},
	}
}

// ErrNotFound is returned when the API answers 404, so callers can treat a resource as absent.
var ErrNotFound = errors.New("not found")

// APIError carries a non-2xx response's status and the server's message.
type APIError struct {
	Status  int
	Message string
}

func (e *APIError) Error() string {
	return fmt.Sprintf("credvane admin API returned %d: %s", e.Status, e.Message)
}

// do sends a request to the admin API. body and out may be nil. A 404 is returned as ErrNotFound.
func (c *Client) do(ctx context.Context, method, path string, body, out any) error {
	var reader io.Reader
	if body != nil {
		encoded, err := json.Marshal(body)
		if err != nil {
			return err
		}
		reader = bytes.NewReader(encoded)
	}
	req, err := http.NewRequestWithContext(ctx, method, c.baseURL+path, reader)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+c.apiKey)
	req.Header.Set("Accept", "application/json")
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	data, _ := io.ReadAll(resp.Body)
	switch {
	case resp.StatusCode == http.StatusNotFound:
		return ErrNotFound
	case resp.StatusCode < 200 || resp.StatusCode >= 300:
		return &APIError{Status: resp.StatusCode, Message: message(data, resp.Status)}
	}
	if out != nil && len(data) > 0 {
		return json.Unmarshal(data, out)
	}
	return nil
}

func message(data []byte, fallback string) string {
	var body struct {
		Message string `json:"message"`
	}
	if json.Unmarshal(data, &body) == nil && body.Message != "" {
		return body.Message
	}
	return fallback
}

// ---- specs (/api/v1/admin/specs) ----

// Spec is a credential spec as the admin API returns it.
type Spec struct {
	ID              string   `json:"id"`
	Key             string   `json:"key"`
	Name            string   `json:"name"`
	Source          string   `json:"source"`
	Description     *string  `json:"description"`
	Instructions    *string  `json:"instructions"`
	Scopes          []string `json:"scopes"`
	AllowUnverified bool     `json:"allowUnverified"`
	RevokeReplaced  bool     `json:"revokeReplaced"`
	Archived        bool     `json:"archived"`
}

// SpecUpsert is the body of PUT /api/v1/admin/specs/{key}.
type SpecUpsert struct {
	Name            string   `json:"name"`
	Source          string   `json:"source,omitempty"`
	Description     *string  `json:"description,omitempty"`
	Instructions    *string  `json:"instructions,omitempty"`
	Scopes          []string `json:"scopes,omitempty"`
	AllowUnverified bool     `json:"allowUnverified"`
	RevokeReplaced  *bool    `json:"revokeReplaced,omitempty"`
}

// GetSpec reads a spec by its key; returns ErrNotFound if it does not exist.
func (c *Client) GetSpec(ctx context.Context, key string) (*Spec, error) {
	var spec Spec
	if err := c.do(ctx, http.MethodGet, specPath(key), nil, &spec); err != nil {
		return nil, err
	}
	return &spec, nil
}

// PutSpec creates or replaces the spec with this key.
func (c *Client) PutSpec(ctx context.Context, key string, in SpecUpsert) (*Spec, error) {
	var spec Spec
	if err := c.do(ctx, http.MethodPut, specPath(key), in, &spec); err != nil {
		return nil, err
	}
	return &spec, nil
}

// DeleteSpec deletes the spec with this key. The admin API's delete is idempotent.
func (c *Client) DeleteSpec(ctx context.Context, key string) error {
	return c.do(ctx, http.MethodDelete, specPath(key), nil, nil)
}

func specPath(key string) string {
	return "/api/v1/admin/specs/" + url.PathEscape(key)
}
