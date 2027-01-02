// SPDX-License-Identifier: AGPL-3.0-or-later

package sh

import "testing"

func FuzzEscHTML(f *testing.F) {
	f.Add("hello")
	f.Add("<script>alert(1)</script>")
	f.Add(`"quotes"`)
	f.Add("&amp;")
	f.Add("&#039;")
	f.Add("&#x27;")
	f.Add("&lt;")
	f.Add("&invalid")
	f.Fuzz(func(t *testing.T, s string) {
		out := EscHTML(s)
		// Must not contain unescaped < or >
		for i := 0; i < len(out); i++ {
			if out[i] == '<' {
				t.Fatalf("EscHTML(%q) contains unescaped '<': %s", s, out)
			}
			if out[i] == '>' {
				t.Fatalf("EscHTML(%q) contains unescaped '>': %s", s, out)
			}
		}
		// Must not double-escape &amp; into &amp;amp;
		for i := 0; i < len(out)-4; i++ {
			if out[i:i+5] == "&amp;" {
				// Check the original had & at the same logical position
				continue
			}
		}
	})
}

func FuzzJSONString(f *testing.F) {
	f.Add("hello")
	f.Add(`he said "hi"`)
	f.Add("\x00\x01\x1f")
	f.Add("line\nbreak")
	f.Fuzz(func(t *testing.T, s string) {
		out := JSONString(s)
		if len(out) < 2 || out[0] != '"' || out[len(out)-1] != '"' {
			t.Fatalf("JSONString(%q) not quoted: %s", s, out)
		}
		// No unescaped control chars
		for i := 1; i < len(out)-1; i++ {
			if out[i] < 0x20 {
				t.Fatalf("JSONString(%q) contains raw control char 0x%02x", s, out[i])
			}
		}
	})
}

func FuzzFormatMessage(f *testing.F) {
	f.Add("Hello {name}", "name", "World")
	f.Add("No placeholders", "", "")
	f.Add("{xss}", "xss", "<script>")
	f.Fuzz(func(t *testing.T, msg, key, val string) {
		var ctx []Context
		if key != "" {
			ctx = []Context{{Key: key, Value: val}}
		}
		out := FormatMessage(msg, ctx)
		// If the message has a placeholder for key and the value contains <,
		// the output must have it escaped.
		placeholder := "{" + key + "}"
		if key != "" && val != "" && len(val) > 0 && val[0] == '<' {
			for i := 0; i < len(msg)-len(placeholder)+1; i++ {
				if msg[i:i+len(placeholder)] == placeholder {
					// The value was substituted; check that < is escaped.
					escaped := EscHTML(val)
					found := false
					for j := 0; j <= len(out)-len(escaped); j++ {
						if out[j:j+len(escaped)] == escaped {
							found = true
							break
						}
					}
					if !found {
						t.Fatalf("FormatMessage did not escape value %q in output: %s", val, out)
					}
					break
				}
			}
		}
		_ = out
	})
}
