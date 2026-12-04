package client

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

// fakeAdminAPI records requests and answers with a fixed status and body.
func fakeAdminAPI(t *testing.T, status int, body string, seen *[]*http.Request, bodies *[]map[string]any) *Client {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		*seen = append(*seen, r)
		var decoded map[string]any
		_ = json.NewDecoder(r.Body).Decode(&decoded)
		*bodies = append(*bodies, decoded)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_, _ = w.Write([]byte(body))
	}))
	t.Cleanup(server.Close)
	return New(server.URL, "cat_test")
}

func TestPutNotificationSettingsOmitsAnUnsetPassword(t *testing.T) {
	var seen []*http.Request
	var bodies []map[string]any
	c := fakeAdminAPI(t, 200, `{"ownerEmails":true,"emailConfigured":true,"smtpPasswordSet":true}`, &seen, &bodies)
	host := "smtp.example.com"

	if _, err := c.PutNotificationSettings(context.Background(), NotificationSettingsUpsert{OwnerEmails: true,
		SMTPHost: &host}); err != nil {
		t.Fatal(err)
	}
	if _, present := bodies[0]["smtpPassword"]; present {
		t.Fatalf("a nil password must be left out so the server keeps the stored one: %v", bodies[0])
	}
	password := "s3cret"
	if _, err := c.PutNotificationSettings(context.Background(), NotificationSettingsUpsert{OwnerEmails: true,
		SMTPHost: &host, SMTPPassword: &password}); err != nil {
		t.Fatal(err)
	}
	if bodies[1]["smtpPassword"] != "s3cret" {
		t.Fatalf("the password is sent when set: %v", bodies[1])
	}
	if seen[0].Method != http.MethodPut || seen[0].URL.Path != "/api/v1/admin/notification-settings" {
		t.Fatalf("unexpected request %s %s", seen[0].Method, seen[0].URL.Path)
	}
	if got := seen[0].Header.Get("Authorization"); got != "Bearer cat_test" {
		t.Fatalf("unexpected Authorization header %q", got)
	}
}

func TestNotificationChannelNamesAreEscapedAndMissingOnesAreNotFound(t *testing.T) {
	var seen []*http.Request
	var bodies []map[string]any
	c := fakeAdminAPI(t, 404, `{"message":"notification channel not found"}`, &seen, &bodies)

	_, err := c.GetNotificationChannel(context.Background(), "Security team/EU")
	if !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected ErrNotFound, got %v", err)
	}
	if got := seen[0].URL.EscapedPath(); got != "/api/v1/admin/notification-channels/Security%20team%2FEU" {
		t.Fatalf("unexpected path %q", got)
	}
}

func TestChannelErrorsCarryTheServersMessage(t *testing.T) {
	var seen []*http.Request
	var bodies []map[string]any
	c := fakeAdminAPI(t, 400, `{"message":"Unknown event NOPE."}`, &seen, &bodies)

	_, err := c.PutNotificationChannel(context.Background(), "x", NotificationChannelUpsert{Address: "a@example.com",
		Events: []string{"NOPE"}, Enabled: true})
	var apiErr *APIError
	if !errors.As(err, &apiErr) || apiErr.Status != 400 || apiErr.Message != "Unknown event NOPE." {
		t.Fatalf("unexpected error %v", err)
	}
	if bodies[0]["enabled"] != true || bodies[0]["address"] != "a@example.com" {
		t.Fatalf("unexpected body %v", bodies[0])
	}
}

func TestAuditStreamHeaderValueIsOnlySentWhenSet(t *testing.T) {
	var seen []*http.Request
	var bodies []map[string]any
	c := fakeAdminAPI(t, 200, `{"id":"s1","name":"Splunk","kind":"HTTP","headerValueSet":true,"actions":[]}`, &seen,
		&bodies)
	url := "https://splunk.example.com/raw"
	if _, err := c.PutAuditStream(context.Background(), "Splunk", AuditStreamUpsert{Kind: "HTTP", URL: &url,
		Actions: []string{}, Enabled: true}); err != nil {
		t.Fatal(err)
	}
	if _, present := bodies[0]["headerValue"]; present {
		t.Fatalf("a nil header value must be left out so the server keeps the stored one: %v", bodies[0])
	}
	if got := seen[0].URL.EscapedPath(); got != "/api/v1/admin/audit-streams/Splunk" {
		t.Fatalf("unexpected path %q", got)
	}
	days := int64(365)
	if _, err := c.PutAuditSettings(context.Background(), AuditSettings{RetentionDays: &days}); err != nil {
		t.Fatal(err)
	}
	if bodies[1]["retentionDays"] != float64(365) {
		t.Fatalf("unexpected body %v", bodies[1])
	}
}
