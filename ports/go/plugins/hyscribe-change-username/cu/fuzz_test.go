// SPDX-License-Identifier: AGPL-3.0-or-later

package cu

import (
	"strings"
	"testing"
)

// FuzzPostField exercises the JSON field parser with arbitrary input.
func FuzzPostField(f *testing.F) {
	f.Add(`{"key":"value"}`, "key")
	f.Add(`{"a":"b","c":"d"}`, "c")
	f.Add(`{}`, "key")
	f.Add(`{"key":"he said \"hi\""}`, "key")
	f.Add(`{"key":"line\nbreak"}`, "key")
	f.Add(``, "key")
	f.Add(`not json`, "key")
	f.Add(`{"key":123}`, "key")
	f.Add(`{"key":null}`, "key")
	f.Fuzz(func(t *testing.T, raw, key string) {
		result := PostField(raw, key)
		// Result must not contain unescaped control characters that
		// were JSON-escaped in the input.
		if strings.ContainsRune(result, 0) {
			t.Errorf("PostField output contains NUL byte")
		}
	})
}

// FuzzEscHTML exercises the HTML escaper with arbitrary input.
func FuzzEscHTML(f *testing.F) {
	f.Add("hello")
	f.Add("<script>alert(1)</script>")
	f.Add(`"quotes" & 'apos'`)
	f.Add("")
	f.Fuzz(func(t *testing.T, s string) {
		result := EscHTML(s)
		for _, c := range result {
			if c == '<' || c == '>' {
				t.Errorf("EscHTML(%q) contains raw %c", s, c)
			}
		}
	})
}

// FuzzResponseJSON exercises the JSON response builder.
func FuzzResponseJSON(f *testing.F) {
	f.Add("OK", "nonce123")
	f.Add(`He said "hello"`, "x")
	f.Add("", "")
	f.Add("<script>", "n\nonce")
	f.Fuzz(func(t *testing.T, message, nonce string) {
		r := Response{Success: true, Message: message, NewNonce: nonce}
		got := r.JSON()
		// Output must be valid JSON: starts with { and ends with }.
		if !strings.HasPrefix(got, `{"success":`) || !strings.HasSuffix(got, `}`) {
			t.Errorf("Response.JSON() not valid JSON shape: %q", got)
		}
		// Must contain the success field.
		if !strings.Contains(got, `"success":true`) {
			t.Errorf("Response.JSON() missing success field: %q", got)
		}
	})
}

// FuzzJSONIntField exercises the numeric JSON field parser.
func FuzzJSONIntField(f *testing.F) {
	f.Add(`{"ID":1}`, "ID")
	f.Add(`{"ID":0}`, "ID")
	f.Add(`{"ID":999999}`, "ID")
	f.Add(`{}`, "ID")
	f.Add(`{"ID":"1"}`, "ID")
	f.Add(`not json`, "ID")
	f.Fuzz(func(t *testing.T, raw, key string) {
		JSONIntField(raw, key) // must not panic
	})
}

// FuzzQueryParam exercises the URL query parameter parser.
func FuzzQueryParam(f *testing.F) {
	f.Add("http://example.com?user_id=2", "user_id")
	f.Add("?a=1&b=2", "b")
	f.Add("", "key")
	f.Add("no-query", "key")
	f.Fuzz(func(t *testing.T, url, key string) {
		QueryParam(url, key) // must not panic
	})
}

// FuzzParseUint exercises the decimal parser.
func FuzzParseUint(f *testing.F) {
	f.Add("0")
	f.Add("123")
	f.Add("")
	f.Add("abc")
	f.Add("12x34")
	f.Fuzz(func(t *testing.T, s string) {
		n := ParseUint(s)
		// A non-zero result must only come from an all-digit string.
		if n > 0 {
			for _, c := range s {
				if c < '0' || c > '9' {
					t.Errorf("ParseUint(%q) = %d but input has non-digit", s, n)
				}
			}
		}
	})
}
