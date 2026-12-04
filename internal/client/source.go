package client

import (
	"context"
	"net/http"
	"net/url"
)

// Source is a credential source as the admin API returns it. Type is "builtin" (github, gitlab, …) or "apikey"
// (apikey:<key>). Only non-secret configuration lives here.
type Source struct {
	ID       string            `json:"id"`
	Name     string            `json:"name"`
	Type     string            `json:"type"`
	BaseURL  *string           `json:"baseUrl"`
	Settings map[string]string `json:"settings"`
}

// SourceUpsert is the body of PUT /api/v1/admin/sources/{id}. name applies only when creating an apikey source. An
// all-empty body resets a built-in source's configuration.
type SourceUpsert struct {
	Name     *string           `json:"name,omitempty"`
	BaseURL  *string           `json:"baseUrl,omitempty"`
	Settings map[string]string `json:"settings,omitempty"`
}

// ListSources returns all sources, built-in and apikey.
func (c *Client) ListSources(ctx context.Context) ([]Source, error) {
	var out []Source
	if err := c.do(ctx, http.MethodGet, "/api/v1/admin/sources", nil, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// GetSource reads a source by id; returns ErrNotFound if it does not exist.
func (c *Client) GetSource(ctx context.Context, id string) (*Source, error) {
	var out Source
	if err := c.do(ctx, http.MethodGet, sourcePath(id), nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// PutSource configures a source: for a built-in it sets base URL and settings; for apikey:<id> it creates the source
// if new, then saves settings.
func (c *Client) PutSource(ctx context.Context, id string, in SourceUpsert) (*Source, error) {
	var out Source
	if err := c.do(ctx, http.MethodPut, sourcePath(id), in, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// DeleteSource deletes an apikey source. Built-in sources cannot be deleted (409); reset them with PutSource instead.
func (c *Client) DeleteSource(ctx context.Context, id string) error {
	return c.do(ctx, http.MethodDelete, sourcePath(id), nil, nil)
}

func sourcePath(id string) string {
	return "/api/v1/admin/sources/" + url.PathEscape(id)
}
