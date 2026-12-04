package client

import (
	"context"
	"net/http"
	"net/url"
)

// NotificationSettings is an organization's email settings as the admin API returns them. The SMTP password is never
// returned; SMTPPasswordSet says whether one is stored.
type NotificationSettings struct {
	OwnerEmails     bool    `json:"ownerEmails"`
	EmailConfigured bool    `json:"emailConfigured"`
	SMTPHost        *string `json:"smtpHost"`
	SMTPPort        *int64  `json:"smtpPort"`
	SMTPSecurity    *string `json:"smtpSecurity"`
	SMTPUsername    *string `json:"smtpUsername"`
	SMTPPasswordSet bool    `json:"smtpPasswordSet"`
	FromAddress     *string `json:"fromAddress"`
	FromName        *string `json:"fromName"`
}

// NotificationSettingsUpsert is the body of PUT /api/v1/admin/notification-settings: the whole object. A nil
// SMTPPassword keeps the stored password.
type NotificationSettingsUpsert struct {
	OwnerEmails  bool    `json:"ownerEmails"`
	SMTPHost     *string `json:"smtpHost,omitempty"`
	SMTPPort     *int64  `json:"smtpPort,omitempty"`
	SMTPSecurity *string `json:"smtpSecurity,omitempty"`
	SMTPUsername *string `json:"smtpUsername,omitempty"`
	SMTPPassword *string `json:"smtpPassword,omitempty"`
	FromAddress  *string `json:"fromAddress,omitempty"`
	FromName     *string `json:"fromName,omitempty"`
}

const notificationSettingsPath = "/api/v1/admin/notification-settings"

// GetNotificationSettings reads the organization's email settings.
func (c *Client) GetNotificationSettings(ctx context.Context) (*NotificationSettings, error) {
	var out NotificationSettings
	if err := c.do(ctx, http.MethodGet, notificationSettingsPath, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// PutNotificationSettings replaces the organization's email settings.
func (c *Client) PutNotificationSettings(ctx context.Context, in NotificationSettingsUpsert) (*NotificationSettings,
	error) {
	var out NotificationSettings
	if err := c.do(ctx, http.MethodPut, notificationSettingsPath, in, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// ResetNotificationSettings turns email off, owner emails back on, and deletes the stored password. Idempotent.
func (c *Client) ResetNotificationSettings(ctx context.Context) error {
	return c.do(ctx, http.MethodDelete, notificationSettingsPath, nil, nil)
}

// NotificationChannel is an email channel: an address and the events it receives. It is keyed by its name.
type NotificationChannel struct {
	ID      string   `json:"id"`
	Name    string   `json:"name"`
	Address string   `json:"address"`
	Events  []string `json:"events"`
	Enabled bool     `json:"enabled"`
}

// NotificationChannelUpsert is the body of PUT /api/v1/admin/notification-channels/{name}.
type NotificationChannelUpsert struct {
	Address string   `json:"address"`
	Events  []string `json:"events"`
	Enabled bool     `json:"enabled"`
}

// GetNotificationChannel reads a channel by name; returns ErrNotFound if it does not exist.
func (c *Client) GetNotificationChannel(ctx context.Context, name string) (*NotificationChannel, error) {
	var out NotificationChannel
	if err := c.do(ctx, http.MethodGet, notificationChannelPath(name), nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// PutNotificationChannel creates the channel if the name is new, or replaces its address, events and switch.
func (c *Client) PutNotificationChannel(ctx context.Context, name string, in NotificationChannelUpsert) (
	*NotificationChannel, error) {
	var out NotificationChannel
	if err := c.do(ctx, http.MethodPut, notificationChannelPath(name), in, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// DeleteNotificationChannel deletes the channel. Idempotent.
func (c *Client) DeleteNotificationChannel(ctx context.Context, name string) error {
	return c.do(ctx, http.MethodDelete, notificationChannelPath(name), nil, nil)
}

// NotificationEvent is an event a channel can subscribe to.
type NotificationEvent struct {
	Name        string `json:"name"`
	Description string `json:"description"`
}

// ListNotificationEvents lists the events channels can subscribe to.
func (c *Client) ListNotificationEvents(ctx context.Context) ([]NotificationEvent, error) {
	var out []NotificationEvent
	if err := c.do(ctx, http.MethodGet, "/api/v1/admin/notification-events", nil, &out); err != nil {
		return nil, err
	}
	return out, nil
}

func notificationChannelPath(name string) string {
	return "/api/v1/admin/notification-channels/" + url.PathEscape(name)
}
