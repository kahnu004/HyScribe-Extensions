// SPDX-License-Identifier: AGPL-3.0-or-later

package sc

import (
	"strings"
	"testing"
)

func TestFindShortcodeByName(t *testing.T) {
	scs := map[string]*Shortcode{
		"hello": {ID: 1, Name: "hello", Content: "<p>Hello</p>"},
	}
	found, msg := FindShortcode(map[string]string{"name": "hello"}, scs)
	if found == nil {
		t.Fatalf("expected shortcode, got nil: %s", msg)
	}
	if found.Name != "hello" {
		t.Errorf("name = %q, want %q", found.Name, "hello")
	}
}

func TestFindShortcodeByID(t *testing.T) {
	scs := map[string]*Shortcode{
		"test-sc": {ID: 42, Name: "test-sc", Content: "content"},
	}
	found, _ := FindShortcode(map[string]string{"sc_id": "42"}, scs)
	if found == nil {
		t.Fatal("expected shortcode by ID")
	}
	if found.ID != 42 {
		t.Errorf("ID = %d, want 42", found.ID)
	}
}

func TestFindShortcodeMissingName(t *testing.T) {
	scs := map[string]*Shortcode{}
	found, msg := FindShortcode(map[string]string{}, scs)
	if found != nil {
		t.Fatal("expected nil for missing name")
	}
	if !strings.Contains(msg, "missing") {
		t.Errorf("expected missing name message: %q", msg)
	}
}

func TestFindShortcodeNotFound(t *testing.T) {
	scs := map[string]*Shortcode{
		"existing": {ID: 1, Name: "existing"},
	}
	found, msg := FindShortcode(map[string]string{"name": "nonexistent"}, scs)
	if found != nil {
		t.Fatal("expected nil for nonexistent")
	}
	if !strings.Contains(msg, "does not exist") {
		t.Errorf("expected not found message: %q", msg)
	}
}

func TestCanDisplay(t *testing.T) {
	tests := []struct {
		name     string
		settings SCSettings
		isMobile bool
		isAdmin  bool
		want     bool
	}{
		{"enabled", DefaultSCSettings(), false, false, true},
		{"disabled", SCSettings{DisableSC: "yes"}, false, false, false},
		{"mobile_only_on_desktop", SCSettings{AllowedDevices: "mobile_only"}, false, false, false},
		{"mobile_only_on_mobile", SCSettings{AllowedDevices: "mobile_only"}, true, false, true},
		{"desktop_only_on_mobile", SCSettings{AllowedDevices: "desktop_only"}, true, false, false},
		{"desktop_only_on_desktop", SCSettings{AllowedDevices: "desktop_only"}, false, false, true},
		{"admin_disabled", SCSettings{DisableAdmin: "yes"}, false, true, false},
		{"admin_enabled", SCSettings{DisableAdmin: "no"}, false, true, true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := CanDisplay(&tc.settings, tc.isMobile, tc.isAdmin)
			if got != tc.want {
				t.Errorf("CanDisplay = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestReplaceCustomParams(t *testing.T) {
	content := "Hello %%name%%, welcome to %%place:Earth%%!"
	params := map[string]string{"name": "World"}
	got := ReplaceCustomParams(content, params, false, nil)
	if !strings.Contains(got, "World") {
		t.Errorf("missing param replacement: %q", got)
	}
	if !strings.Contains(got, "Earth") {
		t.Errorf("missing default value: %q", got)
	}
}

func TestReplaceCustomParamsDefault(t *testing.T) {
	content := "Color: %%color:blue%%"
	got := ReplaceCustomParams(content, map[string]string{}, false, nil)
	if got != "Color: blue" {
		t.Errorf("default not applied: %q", got)
	}
}

func TestReplaceCustomParamsCaseInsensitive(t *testing.T) {
	content := "%%NAME%% says hi"
	params := map[string]string{"name": "Alice"}
	got := ReplaceCustomParams(content, params, false, nil)
	if !strings.Contains(got, "Alice") {
		t.Errorf("case insensitive match failed: %q", got)
	}
}

func TestReplaceCustomParamsWithSanitize(t *testing.T) {
	content := "%%val%%"
	params := map[string]string{"val": "<script>alert(1)</script>"}
	sanitized := false
	kses := func(s string) string {
		sanitized = true
		return "clean"
	}
	got := ReplaceCustomParams(content, params, true, kses)
	if !sanitized {
		t.Error("sanitize not called")
	}
	if got != "clean" {
		t.Errorf("sanitized value not used: %q", got)
	}
}

func TestReplaceWPParams(t *testing.T) {
	content := "Site: $$site_name$$ URL: $$url$$"
	meta := map[string]string{
		"site_name": "My Site",
		"url":       "https://example.com/post/1",
	}
	got := ReplaceWPParams(content, meta, "")
	if !strings.Contains(got, "My Site") {
		t.Errorf("missing site_name: %q", got)
	}
	if !strings.Contains(got, "https://example.com/post/1") {
		t.Errorf("missing url: %q", got)
	}
}

func TestReplaceWPParamsEnclosed(t *testing.T) {
	content := "Before $$enclosed_content$$ After"
	got := ReplaceWPParams(content, map[string]string{}, "MIDDLE")
	if got != "Before MIDDLE After" {
		t.Errorf("enclosed content not replaced: %q", got)
	}
}

func TestReplaceCustomFields(t *testing.T) {
	content := "Price: $$custom_field:price:0$$"
	getMeta := func(key string) string {
		if key == "price" {
			return "29.99"
		}
		return ""
	}
	got := ReplaceCustomFields(content, getMeta, false, nil)
	if !strings.Contains(got, "29.99") {
		t.Errorf("custom field not replaced: %q", got)
	}
}

func TestReplaceCustomFieldsDefault(t *testing.T) {
	content := "Color: $$custom_field:color:red$$"
	got := ReplaceCustomFields(content, func(string) string { return "" }, false, nil)
	if !strings.Contains(got, "red") {
		t.Errorf("default not applied: %q", got)
	}
}

func TestGetSCTag(t *testing.T) {
	tag := GetSCTag("my-snippet")
	if tag != `[sc name="my-snippet"][/sc]` {
		t.Errorf("tag = %q", tag)
	}
}

func TestSanitizeTitleWithDashes(t *testing.T) {
	tests := []struct{ in, want string }{
		{"Hello World", "hello-world"},
		{"my_code", "my_code"},
		{"Test 123", "test-123"},
		{"special!chars@here", "specialcharshere"},
	}
	for _, tc := range tests {
		got := sanitizeTitleWithDashes(tc.in)
		if got != tc.want {
			t.Errorf("sanitize(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestParseSettings(t *testing.T) {
	s := ParseSettings(`{"default_editor":"visual","sanitize_custom_parameters":"no"}`)
	if s.DefaultEditor != "visual" {
		t.Errorf("default_editor = %q", s.DefaultEditor)
	}
	if s.SanitizeCustomParams != "no" {
		t.Errorf("sanitize_custom_parameters = %q", s.SanitizeCustomParams)
	}
}

func TestSettingsJSON(t *testing.T) {
	s := DefaultSettings()
	json := SettingsJSON(&s)
	if !strings.Contains(json, `"default_editor":"code"`) {
		t.Errorf("missing default_editor: %s", json)
	}
	if !strings.Contains(json, `"sanitize_custom_parameters":"yes"`) {
		t.Errorf("missing sanitize field: %s", json)
	}
}

func TestSaveSettings(t *testing.T) {
	post := map[string]string{
		"sc_default_editor":         "visual",
		"sc_list_content":           "200",
		"sc_sanitize_custom_fields": "no",
	}
	result := SaveSettings(post, `{"default_editor":"code","list_content":"no"}`)
	s := ParseSettings(result)
	if s.DefaultEditor != "visual" {
		t.Errorf("default_editor = %q", s.DefaultEditor)
	}
	if s.ListContent != "200" {
		t.Errorf("list_content = %q", s.ListContent)
	}
	if s.SanitizeCustomFields != "no" {
		t.Errorf("sanitize_custom_fields = %q", s.SanitizeCustomFields)
	}
}
