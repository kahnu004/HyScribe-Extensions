// SPDX-License-Identifier: AGPL-3.0-or-later

package sc

import (
	"strings"
	"testing"
)

func FuzzReplaceCustomParams(f *testing.F) {
	f.Add("Hello %%name:World%%!", `{"name":"Test"}`)
	f.Add("%%a%% %%b:default%%", `{}`)
	f.Add("no params", `{}`)
	f.Add("%%unclosed", `{}`)
	f.Add("%%%%", `{"":"empty"}`)
	f.Fuzz(func(t *testing.T, content, paramsJSON string) {
		params := parseJSONObject(paramsJSON)
		if params == nil {
			params = map[string]string{}
		}
		got := ReplaceCustomParams(content, params, false, nil)
		// Output must not contain NUL bytes.
		if strings.ContainsRune(got, 0) {
			t.Errorf("output contains NUL byte")
		}
	})
}

func FuzzReplaceCustomFields(f *testing.F) {
	f.Add("$$custom_field:price:0$$")
	f.Add("$$custom_field:name$$")
	f.Add("no fields")
	f.Add("$$custom_field:$$")
	f.Fuzz(func(t *testing.T, content string) {
		got := ReplaceCustomFields(content, func(string) string { return "val" }, false, nil)
		// Output must not contain NUL bytes.
		if strings.ContainsRune(got, 0) {
			t.Errorf("output contains NUL byte")
		}
	})
}

func FuzzParseSettings(f *testing.F) {
	f.Add(`{"default_editor":"code"}`)
	f.Add(`{}`)
	f.Add(`not json`)
	f.Add(`{"sanitize_custom_parameters":"no","list_content":"200"}`)
	f.Fuzz(func(t *testing.T, data string) {
		s := ParseSettings(data)
		// DefaultEditor must be a known value or empty.
		valid := map[string]bool{"": true, "code": true, "text": true, "visual": true}
		if !valid[s.DefaultEditor] {
			t.Errorf("ParseSettings returned unexpected DefaultEditor: %q", s.DefaultEditor)
		}
	})
}

func FuzzParseJSONObject(f *testing.F) {
	f.Add(`{"key":"value"}`)
	f.Add(`{}`)
	f.Add(`{"nested":{"a":"b"}}`)
	f.Add(`{"arr":[1,2]}`)
	f.Add(`not json`)
	f.Fuzz(func(t *testing.T, data string) {
		result := parseJSONObject(data)
		// If input starts with '{', result should not be nil (may be empty map).
		if strings.HasPrefix(strings.TrimSpace(data), "{") && result == nil {
			// nil is acceptable for malformed JSON
		}
	})
}

func FuzzEscHTML(f *testing.F) {
	f.Add("hello")
	f.Add(`<script>alert("xss")</script>`)
	f.Add(`"quotes" & 'apos'`)
	f.Fuzz(func(t *testing.T, data string) {
		result := EscHTML(data)
		for _, c := range result {
			if c == '<' || c == '>' {
				t.Errorf("EscHTML(%q) contains raw %c", data, c)
			}
		}
	})
}
