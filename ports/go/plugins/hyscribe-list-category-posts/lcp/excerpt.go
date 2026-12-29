// SPDX-License-Identifier: AGPL-3.0-or-later

package lcp

import "strings"

// TrimExcerpt trims text to the given word count, matching
// CatList::lcp_trim_excerpt(). If strip is true, HTML tags are removed first.
func TrimExcerpt(text string, length int, strip bool) string {
	if length <= 0 {
		length = 55
	}
	text = StripShortcodes(text)
	text = strings.ReplaceAll(text, "]]>", "]]&gt;")
	if strip {
		text = StripAllTags(text)
	}
	words := strings.Fields(text)
	if len(words) > length {
		words = words[:length]
		words = append(words, "...")
	}
	return strings.Join(words, " ")
}

// StripShortcodes removes WordPress shortcodes from content.
func StripShortcodes(s string) string {
	var b strings.Builder
	i := 0
	for i < len(s) {
		if s[i] == '[' {
			end := findShortcodeEnd(s, i)
			if end > i {
				i = end
				continue
			}
		}
		b.WriteByte(s[i])
		i++
	}
	return b.String()
}

func findShortcodeEnd(s string, start int) int {
	i := start + 1
	if i >= len(s) || s[i] == '/' {
		return -1
	}
	tagStart := i
	for i < len(s) && s[i] != ']' && s[i] != ' ' && s[i] != '/' {
		i++
	}
	if i >= len(s) || tagStart == i {
		return -1
	}
	tagName := s[tagStart:i]
	for i < len(s) && s[i] != ']' {
		i++
	}
	if i >= len(s) {
		return -1
	}
	i++
	if i >= 2 && s[i-2] == '/' {
		return i
	}
	closer := "[/" + tagName + "]"
	idx := strings.Index(s[i:], closer)
	if idx >= 0 {
		return i + idx + len(closer)
	}
	return i
}

// StripAllTags removes all HTML tags from a string.
func StripAllTags(s string) string {
	var b strings.Builder
	inTag := false
	for i := 0; i < len(s); i++ {
		if s[i] == '<' {
			inTag = true
			continue
		}
		if s[i] == '>' && inTag {
			inTag = false
			continue
		}
		if !inTag {
			b.WriteByte(s[i])
		}
	}
	return b.String()
}
