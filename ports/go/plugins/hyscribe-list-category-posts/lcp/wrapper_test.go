// SPDX-License-Identifier: AGPL-3.0-or-later

package lcp

import (
	"strings"
	"testing"
)

func TestToHTML(t *testing.T) {
	got := ToHTML("p", nil, "hello", true)
	if got != "<p>hello</p>" {
		t.Errorf("ToHTML = %q, want %q", got, "<p>hello</p>")
	}
}

func TestToHTMLWithProps(t *testing.T) {
	got := ToHTML("a", []string{"href", "/url/", "class", "link"}, "click", true)
	if !strings.Contains(got, `href="/url/"`) {
		t.Errorf("missing href: %q", got)
	}
	if !strings.Contains(got, `class="link"`) {
		t.Errorf("missing class: %q", got)
	}
}

func TestToHTMLNoClose(t *testing.T) {
	got := ToHTML("li", nil, "", false)
	if got != "<li>" {
		t.Errorf("ToHTML no close = %q, want %q", got, "<li>")
	}
}

func TestWrapEmpty(t *testing.T) {
	got := Wrap("", "p", "")
	if got != "" {
		t.Errorf("Wrap empty = %q, want empty", got)
	}
}

func TestWrapWithTag(t *testing.T) {
	got := Wrap("hello", "strong", "")
	if got != "<strong>hello</strong>" {
		t.Errorf("Wrap = %q, want %q", got, "<strong>hello</strong>")
	}
}

func TestWrapWithClass(t *testing.T) {
	got := Wrap("hello", "", "myclass")
	if !strings.Contains(got, "<span") {
		t.Errorf("empty tag with class should use span: %q", got)
	}
	if !strings.Contains(got, `class="myclass"`) {
		t.Errorf("missing class: %q", got)
	}
}

func TestWrapScriptRejected(t *testing.T) {
	got := Wrap("evil", "script", "")
	// script tag should be rejected, returning raw info
	if strings.Contains(got, "<script>") {
		t.Errorf("script tag should be rejected: %q", got)
	}
}
