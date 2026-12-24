// SPDX-License-Identifier: AGPL-3.0-or-later

package fb

import "strings"

// EscHTML escapes a string for safe HTML output, matching esc_html().
func EscHTML(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	for _, c := range s {
		switch c {
		case '&':
			b.WriteString("&amp;")
		case '<':
			b.WriteString("&lt;")
		case '>':
			b.WriteString("&gt;")
		case '"':
			b.WriteString("&quot;")
		case '\'':
			b.WriteString("&#039;")
		default:
			b.WriteRune(c)
		}
	}
	return b.String()
}

// EscAttr escapes a string for use in an HTML attribute, matching esc_attr().
func EscAttr(s string) string {
	return EscHTML(s)
}

// EscURL performs minimal URL escaping, matching esc_url().
func EscURL(s string) string {
	s = strings.TrimSpace(s)
	if s == "" {
		return ""
	}
	// Replace & with &amp; for use in HTML attributes, but not &&
	var b strings.Builder
	b.Grow(len(s))
	for i := 0; i < len(s); i++ {
		if s[i] == '&' {
			// Check if already &amp;
			if i+4 < len(s) && s[i:i+5] == "&amp;" {
				b.WriteString("&amp;")
				i += 4
			} else {
				b.WriteString("&amp;")
			}
		} else {
			b.WriteByte(s[i])
		}
	}
	return b.String()
}

// StripTags removes HTML tags from a string, matching wp_strip_all_tags().
func StripTags(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	inTag := false
	for _, c := range s {
		if c == '<' {
			inTag = true
			continue
		}
		if c == '>' {
			inTag = false
			continue
		}
		if !inTag {
			b.WriteRune(c)
		}
	}
	return b.String()
}
