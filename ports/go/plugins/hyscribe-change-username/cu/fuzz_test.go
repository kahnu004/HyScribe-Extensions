// SPDX-License-Identifier: AGPL-3.0-or-later

package cu

import "testing"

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
		PostField(raw, key) // must not panic
	})
}

// FuzzEscHTML exercises the HTML escaper with arbitrary input.
func FuzzEscHTML(f *testing.F) {
	f.Add("hello")
	f.Add("<script>alert(1)</script>")
	f.Add(`"quotes" & 'apos'`)
	f.Add("")
	f.Fuzz(func(t *testing.T, s string) {
		EscHTML(s) // must not panic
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
		r.JSON() // must not panic
	})
}
