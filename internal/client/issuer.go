package client

import (
	"context"
	"net/http"
	"net/url"
)

// Issuer is a configured OIDC issuer as the admin API returns it, keyed by name. Built-in issuers are read-only.
type Issuer struct {
	ID      string  `json:"id"`
	Name    string  `json:"name"`
	Family  string  `json:"family"`
	Address *string `json:"address"`
	URL     string  `json:"url"`
	BuiltIn bool    `json:"builtIn"`
}

// IssuerUpsert is the body of PUT /api/v1/admin/issuers/{name}. Family and address are immutable once set.
type IssuerUpsert struct {
	Family  string  `json:"family"`
	Address *string `json:"address,omitempty"`
}

// ListIssuers returns all issuers, built-in and configured.
func (c *Client) ListIssuers(ctx context.Context) ([]Issuer, error) {
	var out []Issuer
	if err := c.do(ctx, http.MethodGet, "/api/v1/admin/issuers", nil, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// GetIssuer reads an issuer by name; returns ErrNotFound if it does not exist.
func (c *Client) GetIssuer(ctx context.Context, name string) (*Issuer, error) {
	var out Issuer
	if err := c.do(ctx, http.MethodGet, issuerPath(name), nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// PutIssuer creates the issuer with this name. Changing family/address answers 409 (immutable).
func (c *Client) PutIssuer(ctx context.Context, name string, in IssuerUpsert) (*Issuer, error) {
	var out Issuer
	if err := c.do(ctx, http.MethodPut, issuerPath(name), in, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// DeleteIssuer deletes the issuer. Built-in issuers cannot be deleted (409). Idempotent otherwise.
func (c *Client) DeleteIssuer(ctx context.Context, name string) error {
	return c.do(ctx, http.MethodDelete, issuerPath(name), nil, nil)
}

func issuerPath(name string) string {
	return "/api/v1/admin/issuers/" + url.PathEscape(name)
}
