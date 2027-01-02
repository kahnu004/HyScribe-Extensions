// SPDX-License-Identifier: AGPL-3.0-or-later

package sh

import (
	"strings"
	"testing"
)

func TestLogPage_Empty(t *testing.T) {
	html := LogPage(nil, 0, 1, 20, "abc123")
	if !strings.Contains(html, "No events found.") {
		t.Fatalf("expected 'No events found.' in empty log page")
	}
}

func TestLogPage_WithEntries(t *testing.T) {
	entries := []LogEntry{
		{
			Event: Event{
				ID: "1", Date: "2027-01-01 12:00:00", Logger: LoggerPost,
				Level: LevelInfo, Message: "post_created", Initiator: InitiatorUser,
			},
			Contexts: []Context{
				{Key: "_message_key", Value: "post_created"},
				{Key: "post_type", Value: "post"},
				{Key: "post_title", Value: "Test Post"},
			},
			UserLogin: "admin",
			Occasions: 1,
		},
	}
	html := LogPage(entries, 1, 1, 20, "nonce123")
	if !strings.Contains(html, "Test Post") {
		t.Fatalf("expected post title in output")
	}
	if !strings.Contains(html, "admin") {
		t.Fatalf("expected user login in output")
	}
	if !strings.Contains(html, "Posts") {
		t.Fatalf("expected logger name 'Posts' in output")
	}
}

func TestLogPage_Pagination(t *testing.T) {
	entries := []LogEntry{
		{Event: Event{ID: "1", Date: "2027-01-01", Logger: "x", Level: "info", Message: "m", Initiator: "wp_user"}, Occasions: 1},
	}
	html := LogPage(entries, 50, 2, 10, "n")
	if !strings.Contains(html, "50 items") {
		t.Fatalf("expected total count in pagination")
	}
	if !strings.Contains(html, "2 of 5") {
		t.Fatalf("expected page info")
	}
	if !strings.Contains(html, "paged=1") {
		t.Fatalf("expected previous page link")
	}
	if !strings.Contains(html, "paged=3") {
		t.Fatalf("expected next page link")
	}
}

func TestDashboardWidget_Empty(t *testing.T) {
	html := DashboardWidget(nil)
	if !strings.Contains(html, "No events logged yet.") {
		t.Fatalf("expected empty message")
	}
}

func TestDashboardWidget_WithEntries(t *testing.T) {
	entries := []LogEntry{
		{
			Event: Event{
				ID: "1", Date: "2027-01-01", Logger: LoggerUser,
				Level: LevelInfo, Message: "user_logged_in", Initiator: InitiatorUser,
			},
			Contexts:  []Context{{Key: "_message_key", Value: "user_logged_in"}},
			UserLogin: "admin",
			Occasions: 1,
		},
	}
	html := DashboardWidget(entries)
	if !strings.Contains(html, "admin") {
		t.Fatalf("expected user login in widget")
	}
	if !strings.Contains(html, "Logged in") {
		t.Fatalf("expected message text in widget")
	}
}

func TestEventToJSON(t *testing.T) {
	entry := LogEntry{
		Event: Event{
			ID: "42", Date: "2027-01-01 00:00:00", Logger: LoggerPost,
			Level: LevelInfo, Message: "post_created", Initiator: InitiatorUser,
		},
		Contexts: []Context{
			{Key: "_message_key", Value: "post_created"},
			{Key: "post_type", Value: "post"},
			{Key: "post_title", Value: "Hello"},
		},
		Occasions: 1,
	}
	json := EventToJSON(entry)
	if !strings.Contains(json, `"id":42`) {
		t.Fatalf("expected id in JSON: %s", json)
	}
	if !strings.Contains(json, `"logger":"SimplePostLogger"`) {
		t.Fatalf("expected logger in JSON: %s", json)
	}
	if !strings.Contains(json, `"post_title":"Hello"`) {
		t.Fatalf("expected context in JSON: %s", json)
	}
	// Ensure _message_key is excluded from context
	if strings.Contains(json, `"_message_key"`) {
		t.Fatalf("_message_key should be excluded from context: %s", json)
	}
}

func TestEventsToJSON(t *testing.T) {
	json := EventsToJSON(nil, 0, 0, 1)
	if json != `{"events":[],"total":0,"total_pages":0,"page":1}` {
		t.Fatalf("empty events JSON mismatch: %s", json)
	}
}

func TestSettingsLink(t *testing.T) {
	html := SettingsLink("admin.php?page=simple_history_page")
	if !strings.Contains(html, "View history") {
		t.Fatalf("expected link text: %s", html)
	}
	if !strings.Contains(html, "admin.php?page=simple_history_page") {
		t.Fatalf("expected URL in href: %s", html)
	}
}

func TestSettingsPage(t *testing.T) {
	s := DefaultSettings()
	html := SettingsPage("nonce", "<fields>", s)
	if !strings.Contains(html, "Simple History Settings") {
		t.Fatalf("expected settings title")
	}
	if !strings.Contains(html, "Show on dashboard") {
		t.Fatalf("expected dashboard setting")
	}
	if !strings.Contains(html, `checked="checked"`) {
		t.Fatalf("expected checked checkbox for defaults")
	}
}
