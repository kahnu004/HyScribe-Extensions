// SPDX-License-Identifier: AGPL-3.0-or-later

package sc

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

// EscAttr escapes for use in HTML attributes.
func EscAttr(s string) string {
	return EscHTML(s)
}
