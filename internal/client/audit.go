package client

import (
	"context"
	"net/http"
	"net/url"
)

// AuditSettings is how long the organization keeps its audit entries. A nil RetentionDays means forever.
type AuditSettings struct {
	RetentionDays *int64 `json:"retentionDays"`
}

const auditSettingsPath = "/api/v1/admin/audit-settings"

// GetAuditSettings reads the organization's audit retention.
func (c *Client) GetAuditSettings(ctx context.Context) (*AuditSettings, error) {
	var out AuditSettings
	if err := c.do(ctx, http.MethodGet, auditSettingsPath, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// PutAuditSettings sets the retention (nil for forever).
func (c *Client) PutAuditSettings(ctx context.Context, in AuditSettings) (*AuditSettings, error) {
	var out AuditSettings
	if err := c.do(ctx, http.MethodPut, auditSettingsPath, in, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// ResetAuditSettings sets the retention back to forever. Idempotent.
func (c *Client) ResetAuditSettings(ctx context.Context) error {
	return c.do(ctx, http.MethodDelete, auditSettingsPath, nil, nil)
}

// AuditStream forwards audit entries to a SIEM over HTTP or syslog. The header's value is never returned;
// HeaderValueSet says whether one is stored.
type AuditStream struct {
	ID             string   `json:"id"`
	Name           string   `json:"name"`
	Kind           string   `json:"kind"`
	URL            *string  `json:"url"`
	HeaderName     *string  `json:"headerName"`
	HeaderValueSet bool     `json:"headerValueSet"`
	Preset         *string  `json:"preset"`
	Gzip           bool     `json:"gzip"`
	Host           *string  `json:"host"`
	Port           *int64   `json:"port"`
	Transport      *string  `json:"transport"`
	CAPem          *string  `json:"caPem"`
	Actions        []string `json:"actions"`
	MinSeverity    *string  `json:"minSeverity"`
	Enabled        bool     `json:"enabled"`
	LastError      *string  `json:"lastError"`
	Backlog        int64    `json:"backlog"`
}

// AuditStreamUpsert is the body of PUT /api/v1/admin/audit-streams/{name}. A nil HeaderValue keeps the stored one;
// an empty one removes it. StartFrom only applies when the stream is created.
type AuditStreamUpsert struct {
	Kind        string   `json:"kind"`
	URL         *string  `json:"url,omitempty"`
	HeaderName  *string  `json:"headerName,omitempty"`
	HeaderValue *string  `json:"headerValue,omitempty"`
	Preset      *string  `json:"preset,omitempty"`
	Gzip        bool     `json:"gzip"`
	Host        *string  `json:"host,omitempty"`
	Port        *int64   `json:"port,omitempty"`
	Transport   *string  `json:"transport,omitempty"`
	CAPem       *string  `json:"caPem,omitempty"`
	Actions     []string `json:"actions"`
	MinSeverity *string  `json:"minSeverity,omitempty"`
	Enabled     bool     `json:"enabled"`
	StartFrom   *string  `json:"startFrom,omitempty"`
}

// GetAuditStream reads a stream by name; returns ErrNotFound if it does not exist.
func (c *Client) GetAuditStream(ctx context.Context, name string) (*AuditStream, error) {
	var out AuditStream
	if err := c.do(ctx, http.MethodGet, auditStreamPath(name), nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// PutAuditStream creates the stream if the name is new, or replaces its settings. The kind cannot change.
func (c *Client) PutAuditStream(ctx context.Context, name string, in AuditStreamUpsert) (*AuditStream, error) {
	var out AuditStream
	if err := c.do(ctx, http.MethodPut, auditStreamPath(name), in, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// DeleteAuditStream removes the stream. Idempotent.
func (c *Client) DeleteAuditStream(ctx context.Context, name string) error {
	return c.do(ctx, http.MethodDelete, auditStreamPath(name), nil, nil)
}

func auditStreamPath(name string) string {
	return "/api/v1/admin/audit-streams/" + url.PathEscape(name)
}
