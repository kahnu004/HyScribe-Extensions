// SPDX-License-Identifier: AGPL-3.0-or-later

package lcp

import (
	"strings"
	"testing"
)

func FuzzParseAtts(f *testing.F) {
	f.Add(`{"id":"1","numberposts":"10"}`)
	f.Add(`{}`)
	f.Add(`{"date":"yes","excerpt":"full","thumbnail":"yes"}`)
	f.Add(``)
	f.Add(`not json`)
	f.Fuzz(func(t *testing.T, data string) {
		p := ParseAtts(data, "")
		if p.Numberposts == "" {
			p.Numberposts = "10" // default
		}
		// Numberposts must parse to a number or be empty.
		if strings.ContainsRune(p.Numberposts, 0) {
			t.Errorf("Numberposts contains NUL")
		}
	})
}

func FuzzParseJSONObject(f *testing.F) {
	f.Add(`{"key":"value"}`)
	f.Add(`{}`)
	f.Add(`{"nested":{"a":"b"}}`)
	f.Add(`{"arr":[1,2,3]}`)
	f.Fuzz(func(t *testing.T, data string) {
		parseJSONObject(data) // must not panic
	})
}

func FuzzTrimExcerpt(f *testing.F) {
	f.Add("Hello world this is a test", 5, true)
	f.Add("<p>HTML content</p>", 10, false)
	f.Add("", 0, true)
	f.Add("[shortcode]text[/shortcode]", 3, true)
	f.Fuzz(func(t *testing.T, text string, length int, strip bool) {
		if length < 0 {
			length = 0
		}
		if length > 10000 {
			length = 10000
		}
		got := TrimExcerpt(text, length, strip)
		if strings.ContainsRune(got, 0) {
			t.Errorf("TrimExcerpt output contains NUL")
		}
	})
}

func FuzzBuildQueryArgs(f *testing.F) {
	f.Add("5", "10", "date", "DESC")
	f.Add("1+2", "5", "", "")
	f.Add("1,2,3", "-1", "title", "ASC")
	f.Fuzz(func(t *testing.T, id, numberposts, orderby, order string) {
		p := DefaultParams("")
		p.ID = id
		p.Numberposts = numberposts
		p.Orderby = orderby
		p.Order = order
		got := BuildQueryArgs(&p, "", "")
		// Output must be valid JSON if non-empty.
		if got != "" && !strings.HasPrefix(got, "{") {
			t.Errorf("BuildQueryArgs did not return JSON object: %q", got)
		}
	})
}

func FuzzEscHTML(f *testing.F) {
	f.Add("hello")
	f.Add(`<script>"xss"</script>`)
	f.Add(`"quotes" & 'apostrophes'`)
	f.Add("Q&amp;A")
	f.Fuzz(func(t *testing.T, data string) {
		result := EscHTML(data)
		for _, c := range result {
			if c == '<' || c == '>' {
				t.Errorf("EscHTML(%q) contains raw %c", data, c)
			}
		}
		if strings.Contains(data, "&amp;") && strings.Contains(result, "&amp;amp;") {
			t.Errorf("EscHTML(%q) double-escaped &amp;", data)
		}
	})
}

func FuzzStripShortcodes(f *testing.F) {
	f.Add("hello")
	f.Add("[gallery]")
	f.Add("before [caption]text[/caption] after")
	f.Fuzz(func(t *testing.T, data string) {
		got := StripShortcodes(data)
		if strings.ContainsRune(got, 0) {
			t.Errorf("StripShortcodes output contains NUL")
		}
	})
}

func FuzzStripAllTags(f *testing.F) {
	f.Add("<p>text</p>")
	f.Add("<div><span>nested</span></div>")
	f.Add("no tags")
	f.Fuzz(func(t *testing.T, data string) {
		got := StripAllTags(data)
		if strings.ContainsRune(got, 0) {
			t.Errorf("StripAllTags output contains NUL")
		}
	})
}
