// SPDX-License-Identifier: AGPL-3.0-or-later

package fb

import "strings"

// JSONLDItem is a single breadcrumb item for JSON-LD output.
type JSONLDItem struct {
	Name string
	URL  string
}

// RenderJSONLD produces the JSON-LD BreadcrumbList script tag.
func RenderJSONLD(items []JSONLDItem, currentURL string) string {
	if len(items) == 0 {
		return ""
	}

	var b strings.Builder
	b.WriteString("\n<script type=\"application/ld+json\" class=\"flexy-breadcrumb-schema\">")
	b.WriteString("{\"@context\":\"https://schema.org\",\"@type\":\"BreadcrumbList\",\"itemListElement\":[")

	for i, item := range items {
		if i > 0 {
			b.WriteByte(',')
		}
		url := item.URL
		if url == "" {
			url = currentURL
		}
		b.WriteString("{\"@type\":\"ListItem\",\"position\":")
		b.WriteString(itoa(i + 1))
		b.WriteString(",\"name\":")
		b.WriteString(jsonString(StripTags(item.Name)))
		b.WriteString(",\"item\":")
		b.WriteString(jsonString(url))
		b.WriteByte('}')
	}

	b.WriteString("]}")
	b.WriteString("</script>\n")
	return b.String()
}

// jsonString produces a JSON-encoded string with the same hex encoding
// flags PHP uses (JSON_HEX_TAG|JSON_HEX_AMP|JSON_HEX_APOS|JSON_HEX_QUOT).
func jsonString(s string) string {
	var b strings.Builder
	b.Grow(len(s) + 2)
	b.WriteByte('"')
	for _, c := range s {
		switch c {
		case '"':
			b.WriteString("\\u0022")
		case '\'':
			b.WriteString("\\u0027")
		case '&':
			b.WriteString("\\u0026")
		case '<':
			b.WriteString("\\u003C")
		case '>':
			b.WriteString("\\u003E")
		case '\\':
			b.WriteString("\\\\")
		case '\n':
			b.WriteString("\\n")
		case '\r':
			b.WriteString("\\r")
		case '\t':
			b.WriteString("\\t")
		default:
			if c < 0x20 {
				b.WriteString("\\u00")
				b.WriteByte("0123456789abcdef"[c>>4])
				b.WriteByte("0123456789abcdef"[c&0xf])
			} else {
				b.WriteRune(c)
			}
		}
	}
	b.WriteByte('"')
	return b.String()
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var buf [20]byte
	i := len(buf)
	neg := n < 0
	if neg {
		n = -n
	}
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	if neg {
		i--
		buf[i] = '-'
	}
	return string(buf[i:])
}
