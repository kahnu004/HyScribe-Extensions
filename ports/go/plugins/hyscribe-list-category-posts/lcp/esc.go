// SPDX-License-Identifier: AGPL-3.0-or-later

package lcp

import "strings"

// EscHTML escapes HTML special characters, matching esc_html().
func EscHTML(s string) string {
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		switch s[i] {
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
			b.WriteByte(s[i])
		}
	}
	return b.String()
}

// EscAttr escapes for use in HTML attributes, matching esc_attr().
func EscAttr(s string) string {
	return EscHTML(s)
}

// TagEscape sanitizes an HTML tag name, matching tag_escape().
// Only keeps ASCII letters.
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

// sanitizeHTMLClass sanitizes a single CSS class name.
func sanitizeHTMLClass(class string) string {
	var b strings.Builder
	for _, c := range class {
		if (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9') || c == '-' || c == '_' {
			b.WriteRune(c)
		}
	}
	return b.String()
}
