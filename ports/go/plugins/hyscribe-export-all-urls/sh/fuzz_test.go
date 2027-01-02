// SPDX-License-Identifier: AGPL-3.0-or-later

package sh

import "testing"

func FuzzEscHTML(f *testing.F) {
	f.Add("hello")
	f.Add("<script>alert(1)</script>")
	f.Add("&amp;")
	f.Fuzz(func(t *testing.T, s string) {
		out := EscHTML(s)
		for i := 0; i < len(out); i++ {
			if out[i] == '<' {
				t.Fatalf("EscHTML(%q) contains unescaped '<': %s", s, out)
			}
		}
	})
}

func FuzzNeutralize(f *testing.F) {
	f.Add("hello")
	f.Add("=SUM(A1)")
	f.Add("+cmd")
	f.Add("-val")
	f.Add("@import")
	f.Fuzz(func(t *testing.T, s string) {
		out := Neutralize(s)
		if len(s) > 0 {
			first := s[0]
			if first == '=' || first == '+' || first == '-' || first == '@' || first == '\t' || first == '\r' {
				if len(out) < 2 || out[0] != '\'' {
					t.Fatalf("Neutralize(%q) should start with quote: %q", s, out)
				}
			}
		}
	})
}

func FuzzJSONString(f *testing.F) {
	f.Add("hello")
	f.Add(`he said "hi"`)
	f.Add("\x00\x01\x1f")
	f.Fuzz(func(t *testing.T, s string) {
		out := JSONString(s)
		if len(out) < 2 || out[0] != '"' || out[len(out)-1] != '"' {
			t.Fatalf("JSONString(%q) not quoted: %s", s, out)
		}
		for i := 1; i < len(out)-1; i++ {
			if out[i] < 0x20 {
				t.Fatalf("JSONString(%q) contains raw control char 0x%02x", s, out[i])
			}
		}
	})
}
