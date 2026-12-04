package client

import (
	"context"
	"net/http"
	"net/url"
)

// Identity is a service identity as the admin API returns it. It is keyed by its name; it is never hard-deleted, only
// deactivated.
type Identity struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	Active bool   `json:"active"`
}

// GetIdentity reads an identity by name; returns ErrNotFound if it does not exist.
func (c *Client) GetIdentity(ctx context.Context, name string) (*Identity, error) {
	var out Identity
	if err := c.do(ctx, http.MethodGet, identityPath(name), nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// PutIdentity creates the identity if the name is new, or reactivates it if it was deactivated. It takes no body.
func (c *Client) PutIdentity(ctx context.Context, name string) (*Identity, error) {
	var out Identity
	if err := c.do(ctx, http.MethodPut, identityPath(name), nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// DeleteIdentity deactivates the identity (identities are never hard-deleted). Idempotent.
func (c *Client) DeleteIdentity(ctx context.Context, name string) error {
	return c.do(ctx, http.MethodDelete, identityPath(name), nil, nil)
}

func identityPath(name string) string {
	return "/api/v1/admin/identities/" + url.PathEscape(name)
}
