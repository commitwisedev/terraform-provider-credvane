package client

import (
	"context"
	"net/http"
	"net/url"
)

// TrustPolicy is a workload-trust policy as the admin API returns it, keyed by name. It references its identity by name
// and its specs by key; the issuer is a literal URL.
type TrustPolicy struct {
	ID                 string            `json:"id"`
	Name               string            `json:"name"`
	Issuer             string            `json:"issuer"`
	Audience           string            `json:"audience"`
	Claims             map[string]string `json:"claims"`
	Identity           string            `json:"identity"`
	Specs              []string          `json:"specs"`
	MaxTokenAgeMinutes *int64            `json:"maxTokenAgeMinutes"`
	Enabled            bool              `json:"enabled"`
}

// TrustPolicyUpsert is the body of PUT /api/v1/admin/workload-trust/{name}.
type TrustPolicyUpsert struct {
	Issuer             string            `json:"issuer"`
	Audience           string            `json:"audience"`
	Claims             map[string]string `json:"claims,omitempty"`
	Identity           string            `json:"identity"`
	Specs              []string          `json:"specs"`
	MaxTokenAgeMinutes *int64            `json:"maxTokenAgeMinutes,omitempty"`
	Enabled            bool              `json:"enabled"`
}

// GetTrustPolicy reads a policy by name; returns ErrNotFound if it does not exist.
func (c *Client) GetTrustPolicy(ctx context.Context, name string) (*TrustPolicy, error) {
	var out TrustPolicy
	if err := c.do(ctx, http.MethodGet, trustPath(name), nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// PutTrustPolicy creates or replaces the policy with this name.
func (c *Client) PutTrustPolicy(ctx context.Context, name string, in TrustPolicyUpsert) (*TrustPolicy, error) {
	var out TrustPolicy
	if err := c.do(ctx, http.MethodPut, trustPath(name), in, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// DeleteTrustPolicy deletes the policy. Idempotent.
func (c *Client) DeleteTrustPolicy(ctx context.Context, name string) error {
	return c.do(ctx, http.MethodDelete, trustPath(name), nil, nil)
}

func trustPath(name string) string {
	return "/api/v1/admin/workload-trust/" + url.PathEscape(name)
}
