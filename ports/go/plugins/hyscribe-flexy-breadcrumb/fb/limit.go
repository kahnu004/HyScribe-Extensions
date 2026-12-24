// SPDX-License-Identifier: AGPL-3.0-or-later

package fb

import (
	"strings"
	"unicode/utf8"
)

// LimitString truncates a string by words or characters, matching the PHP
// plugin's fbc_limit_strings() method.
func LimitString(s string, style string, limit int, endText string) string {
	clean := StripTags(s)

	if style == "word" {
		if limit <= 0 {
			limit = 4
		}
		return trimWords(clean, limit, endText)
	}

	// character limit
	if limit <= 0 {
		limit = 25
	}
	if utf8.RuneCountInString(clean) > limit {
		runes := []rune(clean)
		return string(runes[:limit]) + endText
	}
	return clean
}

// trimWords limits a string to n words, appending endText if truncated.
// This matches WordPress's wp_trim_words().
func trimWords(s string, n int, endText string) string {
	words := strings.Fields(s)
	if len(words) <= n {
		return strings.Join(words, " ")
	}
	return strings.Join(words[:n], " ") + endText
}
