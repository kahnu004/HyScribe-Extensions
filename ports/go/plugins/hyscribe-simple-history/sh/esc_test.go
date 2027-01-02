// SPDX-License-Identifier: AGPL-3.0-or-later

package sh

import "testing"

func TestEscHTML(t *testing.T) {
	tests := []struct {
		in, want string
	}{
		{"hello", "hello"},
		{"<b>bold</b>", "&lt;b&gt;bold&lt;/b&gt;"},
		{`he said "hi"`, `he said &quot;hi&quot;`},
		{"a&b", "a&amp;b"},
		{"a&amp;b", "a&amp;b"},       // no double-escape
		{"Q&amp;A", "Q&amp;A"},       // entity stays
		{"&#039;", "&#039;"},         // numeric entity stays
		{"&#x27;", "&#x27;"},         // hex entity stays
		{"&lt;", "&lt;"},             // named entity stays
		{"&invalid", "&amp;invalid"}, // not a valid entity
		{"&;", "&amp;;"},             // empty entity name
		{"a'b", "a&#039;b"},
		{"", ""},
	}
	for _, tt := range tests {
		got := EscHTML(tt.in)
		if got != tt.want {
			t.Fatalf("EscHTML(%q) = %q, want %q", tt.in, got, tt.want)
		}
	}
}

func TestJSONString(t *testing.T) {
	tests := []struct {
		in, want string
	}{
		{"hello", `"hello"`},
		{`he said "hi"`, `"he said \"hi\""`},
		{"line\nbreak", `"line\nbreak"`},
		{"tab\there", `"tab\there"`},
		{"\x00\x01\x1f", `"\u0000\u0001\u001f"`},
		{"", `""`},
	}
	for _, tt := range tests {
		got := JSONString(tt.in)
		if got != tt.want {
			t.Fatalf("JSONString(%q) = %q, want %q", tt.in, got, tt.want)
		}
	}
}
