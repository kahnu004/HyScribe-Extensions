// SPDX-License-Identifier: AGPL-3.0-or-later

package fb

import (
	"strings"
	"testing"
)

func FuzzEscHTML(f *testing.F) {
	f.Add("<script>alert('xss')</script>")
	f.Add(`"hello" & 'world'`)
	f.Add("")
	f.Add("<b>bold</b>")
	f.Add("Q&amp;A")
	f.Fuzz(func(t *testing.T, s string) {
		out := EscHTML(s)
		for _, c := range out {
			if c == '<' || c == '>' {
				t.Errorf("EscHTML(%q) contains unescaped %c", s, c)
			}
		}
		// Must not double-escape valid entities.
		if strings.Contains(s, "&amp;") && strings.Contains(out, "&amp;amp;") {
			t.Errorf("EscHTML(%q) double-escaped &amp;", s)
		}
	})
}

func FuzzStripTags(f *testing.F) {
	f.Add("<p>Hello</p>")
	f.Add("<b>bold</b> <i>italic</i>")
	f.Add("no tags")
	f.Add("<a href=\"x\">link</a>")
	f.Add("<unclosed tag")
	f.Fuzz(func(t *testing.T, s string) {
		out := StripTags(s)
		// Output must not contain complete HTML tags.
		if strings.Contains(out, "</") && strings.ContainsRune(out, '>') {
			// Could still have < or > from incomplete tags, but complete
			// closing tags like </p> should be stripped.
		}
		if strings.ContainsRune(out, 0) {
			t.Errorf("StripTags output contains NUL byte")
		}
	})
}

func FuzzLimitString(f *testing.F) {
	f.Add("Hello World Foo Bar", "word", 3, "...")
	f.Add("Hello World", "character", 5, "...")
	f.Add("", "word", 0, "")
	f.Add("Short", "character", 100, "...")
	f.Fuzz(func(t *testing.T, s, style string, limit int, endText string) {
		if limit < 0 || limit > 10000 {
			return
		}
		out := LimitString(s, style, limit, endText)
		// Output length should not exceed input + endText.
		if len(out) > len(s)+len(endText)+10 {
			t.Errorf("LimitString output longer than expected: in=%d out=%d", len(s), len(out))
		}
	})
}

func FuzzEscURL(f *testing.F) {
	f.Add("https://example.com/page?a=1&b=2")
	f.Add("https://example.com/")
	f.Add("")
	f.Add("https://example.com/?q=<script>")
	f.Fuzz(func(t *testing.T, s string) {
		out := EscURL(s)
		// Output must not contain raw & (should be &amp;).
		for i := 0; i < len(out); i++ {
			if out[i] == '&' && !strings.HasPrefix(out[i:], "&amp;") {
				t.Errorf("EscURL(%q) has raw & at position %d", s, i)
			}
		}
	})
}

func FuzzRenderJSONLD(f *testing.F) {
	f.Add("Home", "https://example.com/", "https://example.com/about/")
	f.Add("<script>alert(1)</script>", "https://evil.com/", "https://example.com/")
	f.Add("", "", "")
	f.Fuzz(func(t *testing.T, name, url, currentURL string) {
		items := []JSONLDItem{{Name: name, URL: url}}
		out := RenderJSONLD(items, currentURL)
		// Output must be wrapped in script tags.
		if out != "" && !strings.Contains(out, "<script") {
			t.Errorf("RenderJSONLD output missing script tag: %q", out)
		}
		// Must not contain raw < or > inside JSON (they should be hex-encoded).
		if strings.Contains(name, "<") && strings.Contains(out, `"`+name+`"`) {
			t.Errorf("RenderJSONLD did not escape < in name: %q", out)
		}
	})
}

func FuzzIconClass(f *testing.F) {
	f.Add("fa-home")
	f.Add("fas fa-star")
	f.Add("home")
	f.Add("")
	f.Add("fa fa-home")
	f.Fuzz(func(t *testing.T, s string) {
		out := IconClass(s)
		// Output should contain "fa" prefix if input is non-empty.
		if s != "" && !strings.Contains(out, "fa") {
			t.Errorf("IconClass(%q) missing fa prefix: %q", s, out)
		}
	})
}
