// SPDX-License-Identifier: AGPL-3.0-or-later

package lcp

import (
	"strings"
	"testing"
)

func TestRenderPage(t *testing.T) {
	s := &Settings{
		Numberposts: "15",
		Pagination:  "true",
		Orderby:     "title",
		Order:       "asc",
	}
	html := RenderPage(s, "", `<input type="hidden" name="_wpnonce" value="abc123" />`)
	if !strings.Contains(html, `value="15"`) {
		t.Errorf("numberposts not rendered: %s", html)
	}
	if !strings.Contains(html, "abc123") {
		t.Errorf("nonce not rendered: %s", html)
	}
	if !strings.Contains(html, `List Category Posts`) {
		t.Errorf("missing title: %s", html)
	}
}

func TestRenderPageSaved(t *testing.T) {
	s := DefaultSettings()
	html := RenderPage(&s, "saved", "")
	if !strings.Contains(html, "Settings saved") {
		t.Errorf("saved message not shown: %s", html)
	}
}

func TestSaveSettings(t *testing.T) {
	post := map[string]string{
		"numberposts":    "25",
		"lcp_pagination": "true",
		"lcp_orderby":    "title",
		"lcp_order":      "asc",
	}
	s := SaveSettings(post)
	if s.Numberposts != "25" {
		t.Errorf("numberposts = %q, want %q", s.Numberposts, "25")
	}
	if s.Pagination != "true" {
		t.Errorf("pagination = %q, want %q", s.Pagination, "true")
	}
	if s.Orderby != "title" {
		t.Errorf("orderby = %q, want %q", s.Orderby, "title")
	}
}

func TestSaveSettingsDefaults(t *testing.T) {
	post := map[string]string{}
	s := SaveSettings(post)
	if s.Numberposts != "10" {
		t.Errorf("default numberposts = %q, want %q", s.Numberposts, "10")
	}
	if s.Pagination != "false" {
		t.Errorf("default pagination = %q, want %q", s.Pagination, "false")
	}
}

func TestParsePostDataJSON(t *testing.T) {
	m := ParsePostData(`{"numberposts":"20","lcp_save":"1"}`)
	if m["numberposts"] != "20" {
		t.Errorf("numberposts = %q, want %q", m["numberposts"], "20")
	}
	if m["lcp_save"] != "1" {
		t.Errorf("lcp_save = %q, want %q", m["lcp_save"], "1")
	}
}

func TestMetaLinks(t *testing.T) {
	link := MetaLinks()
	if !strings.Contains(link, "How to use") {
		t.Errorf("meta link missing: %q", link)
	}
	if !strings.Contains(link, "href=") {
		t.Errorf("meta link missing href: %q", link)
	}
}
