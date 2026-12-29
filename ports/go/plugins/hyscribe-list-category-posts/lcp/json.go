// SPDX-License-Identifier: AGPL-3.0-or-later

package lcp

import "strings"

// parseJSONObject reads a flat JSON object into a string map.
// Nested objects and arrays are kept as raw strings.
func parseJSONObject(s string) map[string]string {
	s = strings.TrimSpace(s)
	if len(s) < 2 || s[0] != '{' {
		return nil
	}
	m := make(map[string]string)
	i := 1
	for i < len(s) {
		i = skipWS(s, i)
		if i >= len(s) || s[i] == '}' {
			break
		}
		if s[i] != '"' {
			break
		}
		key, next := readString(s, i)
		i = next
		i = skipWS(s, i)
		if i >= len(s) || s[i] != ':' {
			break
		}
		i++
		i = skipWS(s, i)
		if i >= len(s) {
			break
		}
		val, next2 := readValue(s, i)
		i = next2
		m[key] = val
		i = skipWS(s, i)
		if i < len(s) && s[i] == ',' {
			i++
		}
	}
	return m
}

// parseJSONStringArray reads a JSON array of strings.
func parseJSONStringArray(s string) []string {
	s = strings.TrimSpace(s)
	if len(s) < 2 || s[0] != '[' {
		return nil
	}
	var out []string
	i := 1
	for i < len(s) {
		i = skipWS(s, i)
		if i >= len(s) || s[i] == ']' {
			break
		}
		if s[i] == '"' {
			val, next := readString(s, i)
			out = append(out, val)
			i = next
		} else {
			// number or other literal
			start := i
			for i < len(s) && s[i] != ',' && s[i] != ']' {
				i++
			}
			out = append(out, strings.TrimSpace(s[start:i]))
		}
		i = skipWS(s, i)
		if i < len(s) && s[i] == ',' {
			i++
		}
	}
	return out
}

func skipWS(s string, i int) int {
	for i < len(s) && (s[i] == ' ' || s[i] == '\t' || s[i] == '\n' || s[i] == '\r') {
		i++
	}
	return i
}

func readString(s string, i int) (string, int) {
	if i >= len(s) || s[i] != '"' {
		return "", i
	}
	i++ // skip opening quote
	var b strings.Builder
	for i < len(s) {
		if s[i] == '\\' && i+1 < len(s) {
			switch s[i+1] {
			case '"', '\\', '/':
				b.WriteByte(s[i+1])
				i += 2
			case 'n':
				b.WriteByte('\n')
				i += 2
			case 'r':
				b.WriteByte('\r')
				i += 2
			case 't':
				b.WriteByte('\t')
				i += 2
			case 'b':
				b.WriteByte('\b')
				i += 2
			case 'f':
				b.WriteByte('\f')
				i += 2
			case 'u':
				r, next := readHex4(s, i+2)
				if r >= 0xD800 && r <= 0xDBFF && next+2 <= len(s) && s[next] == '\\' && s[next+1] == 'u' {
					lo, next2 := readHex4(s, next+2)
					r = 0x10000 + (r-0xD800)*0x400 + (lo - 0xDC00)
					next = next2
				}
				b.WriteRune(rune(r))
				i = next
			default:
				b.WriteByte(s[i+1])
				i += 2
			}
		} else if s[i] == '"' {
			i++
			break
		} else {
			b.WriteByte(s[i])
			i++
		}
	}
	return b.String(), i
}

func readHex4(s string, i int) (rune, int) {
	var r rune
	end := i + 4
	if end > len(s) {
		end = len(s)
	}
	for ; i < end; i++ {
		r <<= 4
		c := s[i]
		switch {
		case c >= '0' && c <= '9':
			r |= rune(c - '0')
		case c >= 'a' && c <= 'f':
			r |= rune(c-'a') + 10
		case c >= 'A' && c <= 'F':
			r |= rune(c-'A') + 10
		}
	}
	return r, i
}

func readValue(s string, i int) (string, int) {
	if i >= len(s) {
		return "", i
	}
	switch s[i] {
	case '"':
		val, next := readString(s, i)
		return val, next
	case '{':
		return readNested(s, i, '{', '}')
	case '[':
		return readNested(s, i, '[', ']')
	default:
		start := i
		for i < len(s) && s[i] != ',' && s[i] != '}' && s[i] != ']' {
			i++
		}
		return strings.TrimSpace(s[start:i]), i
	}
}

func readNested(s string, i int, open, close byte) (string, int) {
	depth := 0
	start := i
	inStr := false
	for i < len(s) {
		if inStr {
			if s[i] == '\\' && i+1 < len(s) {
				i += 2
				continue
			}
			if s[i] == '"' {
				inStr = false
			}
		} else {
			if s[i] == '"' {
				inStr = true
			} else if s[i] == open {
				depth++
			} else if s[i] == close {
				depth--
				if depth == 0 {
					i++
					return s[start:i], i
				}
			}
		}
		i++
	}
	return s[start:i], i
}

// jsonString encodes a Go string as a JSON string with quotes.
func jsonString(s string) string {
	var b strings.Builder
	b.WriteByte('"')
	for i := 0; i < len(s); i++ {
		switch s[i] {
		case '"':
			b.WriteString(`\"`)
		case '\\':
			b.WriteString(`\\`)
		case '\n':
			b.WriteString(`\n`)
		case '\r':
			b.WriteString(`\r`)
		case '\t':
			b.WriteString(`\t`)
		default:
			b.WriteByte(s[i])
		}
	}
	b.WriteByte('"')
	return b.String()
}

// jsonEsc escapes a string for embedding in a JSON string (no surrounding quotes).
func jsonEsc(s string) string {
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		switch s[i] {
		case '"':
			b.WriteString(`\"`)
		case '\\':
			b.WriteString(`\\`)
		case '\n':
			b.WriteString(`\n`)
		default:
			b.WriteByte(s[i])
		}
	}
	return b.String()
}
