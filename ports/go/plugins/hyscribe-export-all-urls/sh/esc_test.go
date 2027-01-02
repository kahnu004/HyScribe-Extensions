// SPDX-License-Identifier: AGPL-3.0-or-later

package sh

import "testing"

func TestEscHTML(t *testing.T) {
	tests := []struct{ in, want string }{
		{"hello", "hello"},
		{"<b>bold</b>", "&lt;b&gt;bold&lt;/b&gt;"},
		{`he said "hi"`, `he said &quot;hi&quot;`},
		{"a&b", "a&amp;b"},
		{"a&amp;b", "a&amp;b"},
		{"&#039;", "&#039;"},
		{"", ""},
	}
	for _, tt := range tests {
		got := EscHTML(tt.in)
		if got != tt.want {
			t.Fatalf("EscHTML(%q) = %q, want %q", tt.in, got, tt.want)
		}
	}
}

func TestNeutralize(t *testing.T) {
	tests := []struct{ in, want string }{
		{"hello", "hello"},
		{"=SUM(A1)", "'=SUM(A1)"},
		{"+cmd", "'+cmd"},
		{"-val", "'-val"},
		{"@import", "'@import"},
		{"", ""},
		{"normal text", "normal text"},
	}
	for _, tt := range tests {
		got := Neutralize(tt.in)
		if got != tt.want {
			t.Fatalf("Neutralize(%q) = %q, want %q", tt.in, got, tt.want)
		}
	}
}

func TestCSVLine(t *testing.T) {
	got := CSVLine([]string{"hello", "he said \"hi\"", "=SUM"})
	want := "\"hello\",\"he said \"\"hi\"\"\",\"'=SUM\"\r\n"
	if got != want {
		t.Fatalf("CSVLine = %q, want %q", got, want)
	}
}

func TestJSONRecord(t *testing.T) {
	labels := []string{"Title", "URL"}
	row := []string{"Hello World", "https://example.com/"}
	got := JSONRecord(labels, row)
	if indexOf(got, `"Title":"Hello World"`) < 0 {
		t.Fatalf("JSONRecord missing Title: %s", got)
	}
	if indexOf(got, `"URL":"https://example.com/"`) < 0 {
		t.Fatalf("JSONRecord missing URL: %s", got)
	}
}

func indexOf(s, sub string) int {
	for i := 0; i <= len(s)-len(sub); i++ {
		if s[i:i+len(sub)] == sub {
			return i
		}
	}
	return -1
}
