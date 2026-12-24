// SPDX-License-Identifier: AGPL-3.0-or-later

package fb

import "testing"

func FuzzEscHTML(f *testing.F) {
	f.Add("<script>alert('xss')</script>")
	f.Add(`"hello" & 'world'`)
	f.Add("")
	f.Add("<b>bold</b>")
	f.Fuzz(func(t *testing.T, s string) {
		out := EscHTML(s)
		// Output must not contain unescaped < or >
		for _, c := range out {
			if c == '<' || c == '>' {
				t.Errorf("EscHTML(%q) contains unescaped %c", s, c)
			}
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
		_ = out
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
		_ = out
	})
}

func FuzzEscURL(f *testing.F) {
	f.Add("https://example.com/page?a=1&b=2")
	f.Add("https://example.com/")
	f.Add("")
	f.Add("https://example.com/?q=<script>")
	f.Fuzz(func(t *testing.T, s string) {
		out := EscURL(s)
		_ = out
	})
}

func FuzzRenderJSONLD(f *testing.F) {
	f.Add("Home", "https://example.com/", "https://example.com/about/")
	f.Add("<script>alert(1)</script>", "https://evil.com/", "https://example.com/")
	f.Add("", "", "")
	f.Fuzz(func(t *testing.T, name, url, currentURL string) {
		items := []JSONLDItem{{Name: name, URL: url}}
		out := RenderJSONLD(items, currentURL)
		_ = out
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
		_ = out
	})
}
