// SPDX-License-Identifier: AGPL-3.0-or-later

package sc

import "strings"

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
		key, next := readStr(s, i)
		i = next
		i = skipWS(s, i)
		if i >= len(s) || s[i] != ':' {
			break
		}
		i++
		i = skipWS(s, i)
		val, next2 := readVal(s, i)
		i = next2
		m[key] = val
		i = skipWS(s, i)
		if i < len(s) && s[i] == ',' {
			i++
		}
	}
	return m
}

func skipWS(s string, i int) int {
	for i < len(s) && (s[i] == ' ' || s[i] == '\t' || s[i] == '\n' || s[i] == '\r') {
		i++
	}
	return i
}

func readStr(s string, i int) (string, int) {
	if i >= len(s) || s[i] != '"' {
		return "", i
	}
	i++
	var b strings.Builder
	for i < len(s) {
		if s[i] == '\\' && i+1 < len(s) {
			switch s[i+1] {
			case '"', '\\', '/':
				b.WriteByte(s[i+1])
			case 'n':
				b.WriteByte('\n')
			case 'r':
				b.WriteByte('\r')
			case 't':
				b.WriteByte('\t')
			default:
				b.WriteByte(s[i+1])
			}
			i += 2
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

func readVal(s string, i int) (string, int) {
	if i >= len(s) {
		return "", i
	}
	switch s[i] {
	case '"':
		return readStr(s, i)
	case '{', '[':
		return readNested(s, i)
	default:
		start := i
		for i < len(s) && s[i] != ',' && s[i] != '}' && s[i] != ']' {
			i++
		}
		return strings.TrimSpace(s[start:i]), i
	}
}

func readNested(s string, i int) (string, int) {
	open := s[i]
	close := byte('}')
	if open == '[' {
		close = ']'
	}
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
