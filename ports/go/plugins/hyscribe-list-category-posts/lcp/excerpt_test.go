// SPDX-License-Identifier: AGPL-3.0-or-later

package lcp

import (
	"strings"
	"testing"
)

func TestTrimExcerptWords(t *testing.T) {
	text := "one two three four five six seven eight nine ten"
	got := TrimExcerpt(text, 5, true)
	words := strings.Fields(got)
	// 5 words + "..." = 6 items
	if len(words) != 6 {
		t.Errorf("expected 6 items (5 words + ...), got %d: %q", len(words), got)
	}
	if words[5] != "..." {
		t.Errorf("last word should be ...: %q", got)
	}
}

func TestTrimExcerptShort(t *testing.T) {
	text := "short text"
	got := TrimExcerpt(text, 10, true)
	if strings.Contains(got, "...") {
		t.Errorf("short text should not have ...: %q", got)
	}
}

func TestTrimExcerptStripTags(t *testing.T) {
	text := "<p>Hello <strong>World</strong></p>"
	got := TrimExcerpt(text, 10, true)
	if strings.Contains(got, "<p>") {
		t.Errorf("tags should be stripped: %q", got)
	}
	if !strings.Contains(got, "Hello") {
		t.Errorf("text should remain: %q", got)
	}
}

func TestTrimExcerptNoStrip(t *testing.T) {
	text := "<p>Hello World</p>"
	got := TrimExcerpt(text, 10, false)
	if !strings.Contains(got, "<p>") {
		t.Errorf("tags should be kept: %q", got)
	}
}

func TestTrimExcerptStripShortcodes(t *testing.T) {
	text := "before [gallery] after more text here"
	got := TrimExcerpt(text, 10, true)
	if strings.Contains(got, "[gallery]") {
		t.Errorf("shortcode should be stripped: %q", got)
	}
}

func TestStripShortcodes(t *testing.T) {
	tests := []struct{ input, want string }{
		{"hello", "hello"},
		{"before [gallery] after", "before  after"},
		{"before [caption]text[/caption] after", "before  after"},
		{"[sc]", ""},
	}
	for _, tc := range tests {
		got := StripShortcodes(tc.input)
		if got != tc.want {
			t.Errorf("StripShortcodes(%q) = %q, want %q", tc.input, got, tc.want)
		}
	}
}

func TestStripAllTags(t *testing.T) {
	tests := []struct{ input, want string }{
		{"<p>hello</p>", "hello"},
		{"no tags", "no tags"},
		{"<div><span>nested</span></div>", "nested"},
		{"<br/>text", "text"},
	}
	for _, tc := range tests {
		got := StripAllTags(tc.input)
		if got != tc.want {
			t.Errorf("StripAllTags(%q) = %q, want %q", tc.input, got, tc.want)
		}
	}
}
