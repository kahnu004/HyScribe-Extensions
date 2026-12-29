// SPDX-License-Identifier: AGPL-3.0-or-later

package lcp

import "strings"

// ToHTML builds an HTML element. If close is false the closing tag is omitted.
// Props is an alternating list of key, value pairs.
func ToHTML(tag string, props []string, content string, close bool) string {
	tag = TagEscape(tag)
	if tag == "" {
		return content
	}
	var b strings.Builder
	b.WriteByte('<')
	b.WriteString(tag)
	for i := 0; i+1 < len(props); i += 2 {
		b.WriteByte(' ')
		b.WriteString(props[i])
		b.WriteString(`="`)
		b.WriteString(props[i+1])
		b.WriteByte('"')
	}
	b.WriteByte('>')
	b.WriteString(content)
	if close {
		b.WriteString("</")
		b.WriteString(tag)
		b.WriteByte('>')
	}
	return b.String()
}

// Wrap wraps info with a tag and CSS class. If tag is empty but class is set,
// uses span. If info is empty, returns empty. Matches LcpWrapper.wrap().
func Wrap(info, tag, cssClass string) string {
	if info == "" {
		return ""
	}
	tag = strings.ToLower(strings.TrimSpace(tag))
	// Security: reject script tag.
	if TagEscape(tag) == "script" {
		tag = ""
	}
	if tag == "" && cssClass != "" {
		tag = "span"
	}
	if tag == "" {
		return info
	}
	if cssClass == "" {
		return ToHTML(tag, nil, info, true)
	}
	return ToHTML(tag, []string{"class", SanitizeHTMLClasses(cssClass)}, info, true)
}
