// SPDX-License-Identifier: AGPL-3.0-or-later

package sh

// EscHTML escapes HTML special characters without double-escaping valid
// entities. PHP's esc_html() leaves &amp;, &#039;, &#xNN; and &name;
// alone, so this does the same.
func EscHTML(s string) string {
	var b []byte
	for i := 0; i < len(s); i++ {
		switch s[i] {
		case '&':
			if isEntity(s, i) {
				b = append(b, '&')
			} else {
				b = append(b, "&amp;"...)
			}
		case '<':
			b = append(b, "&lt;"...)
		case '>':
			b = append(b, "&gt;"...)
		case '"':
			b = append(b, "&quot;"...)
		case '\'':
			b = append(b, "&#039;"...)
		default:
			b = append(b, s[i])
		}
	}
	return string(b)
}

// isEntity checks whether s[i] is the start of a valid HTML entity.
func isEntity(s string, i int) bool {
	j := i + 1
	if j >= len(s) {
		return false
	}
	if s[j] == '#' {
		j++
		if j >= len(s) {
			return false
		}
		if s[j] == 'x' || s[j] == 'X' {
			j++
			start := j
			for j < len(s) && isHexDigit(s[j]) {
				j++
			}
			if j == start || j >= len(s) || s[j] != ';' {
				return false
			}
			return true
		}
		start := j
		for j < len(s) && s[j] >= '0' && s[j] <= '9' {
			j++
		}
		if j == start || j >= len(s) || s[j] != ';' {
			return false
		}
		return true
	}
	start := j
	for j < len(s) && isLetter(s[j]) {
		j++
	}
	if j == start || j >= len(s) || s[j] != ';' {
		return false
	}
	return true
}

func isHexDigit(c byte) bool {
	return (c >= '0' && c <= '9') || (c >= 'a' && c <= 'f') || (c >= 'A' && c <= 'F')
}

func isLetter(c byte) bool {
	return (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z')
}

// EscAttr escapes for use in HTML attributes.
func EscAttr(s string) string { return EscHTML(s) }

// JSONString produces a JSON string literal with proper escaping.
func JSONString(s string) string {
	var b []byte
	b = append(b, '"')
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch c {
		case '"':
			b = append(b, `\"`...)
		case '\\':
			b = append(b, `\\`...)
		case '\n':
			b = append(b, `\n`...)
		case '\r':
			b = append(b, `\r`...)
		case '\t':
			b = append(b, `\t`...)
		default:
			if c < 0x20 {
				b = append(b, `\u00`...)
				b = append(b, "0123456789abcdef"[c>>4])
				b = append(b, "0123456789abcdef"[c&0xf])
			} else {
				b = append(b, c)
			}
		}
	}
	b = append(b, '"')
	return string(b)
}
