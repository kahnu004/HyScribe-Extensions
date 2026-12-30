// SPDX-License-Identifier: AGPL-3.0-or-later

package lcp

import "strings"

// EscHTML escapes HTML special characters without double-escaping valid
// entities. Matches WordPress esc_html / _wp_specialchars behavior.
func EscHTML(s string) string {
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		switch s[i] {
		case '&':
			if isEntity(s[i:]) {
				b.WriteByte('&')
			} else {
				b.WriteString("&amp;")
			}
		case '<':
			b.WriteString("&lt;")
		case '>':
			b.WriteString("&gt;")
		case '"':
			b.WriteString("&quot;")
		case '\'':
			b.WriteString("&#039;")
		default:
			b.WriteByte(s[i])
		}
	}
	return b.String()
}

func isEntity(s string) bool {
	if len(s) < 3 || s[0] != '&' {
		return false
	}
	if s[1] == '#' {
		if len(s) > 2 && (s[2] == 'x' || s[2] == 'X') {
			for j := 3; j < len(s); j++ {
				if s[j] == ';' && j > 3 {
					return true
				}
				if !((s[j] >= '0' && s[j] <= '9') || (s[j] >= 'a' && s[j] <= 'f') || (s[j] >= 'A' && s[j] <= 'F')) {
					return false
				}
			}
			return false
		}
		for j := 2; j < len(s); j++ {
			if s[j] == ';' && j > 2 {
				return true
			}
			if s[j] < '0' || s[j] > '9' {
				return false
			}
		}
		return false
	}
	for j := 1; j < len(s) && j < 32; j++ {
		if s[j] == ';' && j > 1 {
			return true
		}
		c := s[j]
		if !((c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9')) {
			return false
		}
	}
	return false
}

// EscAttr escapes for use in HTML attributes, matching esc_attr().
func EscAttr(s string) string {
	return EscHTML(s)
}

// TagEscape sanitizes an HTML tag name, matching tag_escape().
func TagEscape(tag string) string {
	var b strings.Builder
	for i := 0; i < len(tag); i++ {
		c := tag[i]
		if (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9') {
			b.WriteByte(c)
		}
	}
	return strings.ToLower(b.String())
}

// SanitizeHTMLClasses sanitizes multiple CSS class names.
func SanitizeHTMLClasses(classes string) string {
	parts := strings.Fields(classes)
	for i, p := range parts {
		parts[i] = sanitizeHTMLClass(p)
	}
	return strings.Join(parts, " ")
}

func sanitizeHTMLClass(class string) string {
	var b strings.Builder
	for _, c := range class {
		if (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9') || c == '-' || c == '_' {
			b.WriteRune(c)
		}
	}
	return b.String()
}
