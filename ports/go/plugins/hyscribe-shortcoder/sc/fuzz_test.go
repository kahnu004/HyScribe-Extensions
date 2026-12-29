// SPDX-License-Identifier: AGPL-3.0-or-later

package sc

import "testing"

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
		ReplaceCustomParams(content, params, false, nil) // Must not panic.
	})
}

func FuzzReplaceCustomFields(f *testing.F) {
	f.Add("$$custom_field:price:0$$")
	f.Add("$$custom_field:name$$")
	f.Add("no fields")
	f.Add("$$custom_field:$$")
	f.Fuzz(func(t *testing.T, content string) {
		ReplaceCustomFields(content, func(string) string { return "val" }, false, nil) // Must not panic.
	})
}

func FuzzParseSettings(f *testing.F) {
	f.Add(`{"default_editor":"code"}`)
	f.Add(`{}`)
	f.Add(`not json`)
	f.Add(`{"sanitize_custom_parameters":"no","list_content":"200"}`)
	f.Fuzz(func(t *testing.T, data string) {
		ParseSettings(data) // Must not panic.
	})
}

func FuzzParseJSONObject(f *testing.F) {
	f.Add(`{"key":"value"}`)
	f.Add(`{}`)
	f.Add(`{"nested":{"a":"b"}}`)
	f.Add(`{"arr":[1,2]}`)
	f.Add(`not json`)
	f.Fuzz(func(t *testing.T, data string) {
		parseJSONObject(data) // Must not panic.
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
