// SPDX-License-Identifier: AGPL-3.0-or-later

package sh

import (
	"strings"
	"testing"
)

func TestLogPage_Empty(t *testing.T) {
	html := LogPage(nil, 0, 1, 20, "abc123", "/settings", 60, "simple_history_admin_menu_page")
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
	html := LogPage(entries, 1, 1, 20, "nonce123", "/settings", 60, "simple_history_admin_menu_page")
	if !strings.Contains(html, "Test Post") {
		t.Fatalf("expected post title in output")
	}
	if !strings.Contains(html, "admin") {
		t.Fatalf("expected user login in output")
	}
	if !strings.Contains(html, "Simple History") {
		t.Fatalf("expected header title")
	}
}

func TestLogPage_Pagination(t *testing.T) {
	entries := []LogEntry{
		{Event: Event{ID: "1", Date: "2027-01-01", Logger: "x", Level: "info", Message: "m", Initiator: "wp_user"}, Occasions: 1},
	}
	html := LogPage(entries, 50, 2, 10, "n", "/s", 60, "slug")
	if !strings.Contains(html, "50 events") {
		t.Fatalf("expected total count")
	}
	if !strings.Contains(html, "Page 2 of 5") {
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
	html := SettingsLink("admin.php?page=simple_history_admin_menu_page")
	if !strings.Contains(html, "View history") {
		t.Fatalf("expected link text: %s", html)
	}
	if !strings.Contains(html, "simple_history_admin_menu_page") {
		t.Fatalf("expected URL in href: %s", html)
	}
}

func TestSettingsPage(t *testing.T) {
	s := DefaultSettings()
	html := SettingsPage("<fields>", s, "simple_history_admin_menu_page", "general", "admin@example.com")
	if !strings.Contains(html, "Simple History") {
		t.Fatalf("expected header title")
	}
	if !strings.Contains(html, "on the dashboard") {
		t.Fatalf("expected dashboard setting")
	}
	if !strings.Contains(html, "History menu position") {
		t.Fatalf("expected menu position setting")
	}
	if !strings.Contains(html, "Top of main menu") {
		t.Fatalf("expected menu position radio")
	}
	if !strings.Contains(html, `checked="checked"`) {
		t.Fatalf("expected checked checkbox for defaults")
	}
	if !strings.Contains(html, "simple_history_show_on_dashboard") {
		t.Fatalf("expected option name matching PHP")
	}
	if !strings.Contains(html, "simple_history_menu_page_location") {
		t.Fatalf("expected menu location option name")
	}
}

func TestSettingsPage_Tabs(t *testing.T) {
	s := DefaultSettings()
	html := SettingsPage("<fields>", s, "simple_history_admin_menu_page", "general", "admin@example.com")
	tabs := []string{"General", "Email Reports", "Message Control", "Failed login attempts", "Alerts", "Log Forwarding", "Privacy"}
	for _, tab := range tabs {
		if !strings.Contains(html, tab) {
			t.Fatalf("expected settings tab %q in output", tab)
		}
	}
	if !strings.Contains(html, "Retention period") {
		t.Fatalf("expected retention period field in general tab")
	}
}

func TestSettingsPage_EmailTab(t *testing.T) {
	s := DefaultSettings()
	html := SettingsPage("<fields>", s, "simple_history_admin_menu_page", "email_reports", "admin@example.com")
	if !strings.Contains(html, "Email Reports") {
		t.Fatalf("expected email reports heading")
	}
	if !strings.Contains(html, "Enable weekly digest") {
		t.Fatalf("expected enable checkbox")
	}
	if !strings.Contains(html, "simple_history_email_report_enabled") {
		t.Fatalf("expected option name for enable")
	}
	if !strings.Contains(html, "simple_history_email_report_recipients") {
		t.Fatalf("expected option name for recipients")
	}
	if !strings.Contains(html, "options.php") {
		t.Fatalf("expected form action to options.php")
	}
	if !strings.Contains(html, "admin@example.com") {
		t.Fatalf("expected admin email next to Site admin checkbox")
	}
}

func TestSettingsPage_PrivacyTab(t *testing.T) {
	s := DefaultSettings()
	html := SettingsPage("", s, "simple_history_admin_menu_page", "privacy", "")
	if !strings.Contains(html, "Compliance") {
		t.Fatalf("expected compliance heading")
	}
	if !strings.Contains(html, "personal-data tools") {
		t.Fatalf("expected personal data info")
	}
	if !strings.Contains(html, "erasure") {
		t.Fatalf("expected erasure info")
	}
}

func TestSettingsPage_MessageControl(t *testing.T) {
	s := DefaultSettings()
	html := SettingsPage("", s, "simple_history_admin_menu_page", "message_control", "")
	if !strings.Contains(html, "Message Control") {
		t.Fatalf("expected Message Control heading")
	}
	if !strings.Contains(html, "User Logger") {
		t.Fatalf("expected logger table preview")
	}
	if !strings.Contains(html, "Upgrade to Premium") {
		t.Fatalf("expected premium upgrade link")
	}
}

func TestSettingsPage_FailedLogins(t *testing.T) {
	s := DefaultSettings()
	html := SettingsPage("", s, "simple_history_admin_menu_page", "failed_logins", "")
	if !strings.Contains(html, "Failed Login Attempts") {
		t.Fatalf("expected heading")
	}
	if !strings.Contains(html, "Existing users") {
		t.Fatalf("expected existing users section")
	}
	if !strings.Contains(html, "Non-existing users") {
		t.Fatalf("expected non-existing users section")
	}
	if !strings.Contains(html, "Combine attempts") {
		t.Fatalf("expected combine attempts section")
	}
}

func TestSettingsPage_Alerts(t *testing.T) {
	s := DefaultSettings()
	html := SettingsPage("", s, "simple_history_admin_menu_page", "alerts", "")
	if !strings.Contains(html, "Destinations") {
		t.Fatalf("expected destinations section")
	}
	if !strings.Contains(html, "Slack") {
		t.Fatalf("expected Slack destination")
	}
	if !strings.Contains(html, "Security Alerts") {
		t.Fatalf("expected presets section")
	}
}

func TestSettingsPage_LogForwarding(t *testing.T) {
	s := DefaultSettings()
	html := SettingsPage("", s, "simple_history_admin_menu_page", "log_forwarding", "")
	if !strings.Contains(html, "Syslog") {
		t.Fatalf("expected syslog teaser")
	}
	if !strings.Contains(html, "Remote Database") {
		t.Fatalf("expected remote database teaser")
	}
}

func TestSettingsPage_Licences(t *testing.T) {
	s := DefaultSettings()
	html := SettingsPage("", s, "simple_history_admin_menu_page", "licences", "")
	if !strings.Contains(html, "License information") {
		t.Fatalf("expected licence heading")
	}
	if !strings.Contains(html, "My orders") {
		t.Fatalf("expected billing links")
	}
}

func TestStatsPage(t *testing.T) {
	entries := []LogEntry{
		{
			Event:     Event{ID: "1", Date: "2027-01-01", Logger: LoggerPost, Level: LevelInfo, Message: "post_created", Initiator: InitiatorUser},
			UserID:    "1",
			UserLogin: "admin",
			Occasions: 1,
		},
		{
			Event:     Event{ID: "2", Date: "2027-01-01", Logger: LoggerUser, Level: LevelInfo, Message: "user_logged_in", Initiator: InitiatorUser},
			UserID:    "1",
			UserLogin: "admin",
			Occasions: 1,
		},
	}
	html := StatsPage(entries, 2, "/settings", 60, "simple_history_admin_menu_page")
	if !strings.Contains(html, "Total events") {
		t.Fatalf("expected 'Total events' stats card")
	}
	if !strings.Contains(html, "Activity breakdown") {
		t.Fatalf("expected activity breakdown table")
	}
	if !strings.Contains(html, "Activity by date") {
		t.Fatalf("expected chart section")
	}
	if !strings.Contains(html, "Simple History") {
		t.Fatalf("expected header")
	}
}

func TestToolsPage(t *testing.T) {
	html := ToolsPage("/settings", 60, "simple_history_admin_menu_page")
	if !strings.Contains(html, "Export") {
		t.Fatalf("expected export section")
	}
	if !strings.Contains(html, "Tools") {
		t.Fatalf("expected tools section")
	}
}

func TestHelpPage(t *testing.T) {
	html := HelpPage("/settings", 60, "simple_history_admin_menu_page")
	if !strings.Contains(html, "Help") {
		t.Fatalf("expected help section")
	}
	if !strings.Contains(html, "Getting started") {
		t.Fatalf("expected getting started section")
	}
}

func TestPromoPage(t *testing.T) {
	html := PromoPage("/settings", 60, "simple_history_admin_menu_page")
	if !strings.Contains(html, "Get Simple History Premium") {
		t.Fatalf("expected premium promo title")
	}
	if !strings.Contains(html, "Export to CSV") {
		t.Fatalf("expected feature list")
	}
}

func TestAvatarLetter(t *testing.T) {
	if got := avatarLetter("admin"); got != "A" {
		t.Fatalf("avatarLetter(admin) = %q, want A", got)
	}
	if got := avatarLetter("User"); got != "U" {
		t.Fatalf("avatarLetter(User) = %q, want U", got)
	}
	if got := avatarLetter(""); got != "?" {
		t.Fatalf("avatarLetter('') = %q, want ?", got)
	}
}
