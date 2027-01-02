// SPDX-License-Identifier: AGPL-3.0-or-later

package sh

import "testing"

func TestFormatMessage(t *testing.T) {
	tests := []struct {
		message string
		ctx     []Context
		want    string
	}{
		{
			"Created {post_type} \"{post_title}\"",
			[]Context{{Key: "post_type", Value: "post"}, {Key: "post_title", Value: "Hello World"}},
			"Created post \"Hello World\"",
		},
		{
			"No placeholders here",
			nil,
			"No placeholders here",
		},
		{
			"User {login} logged in",
			[]Context{{Key: "login", Value: "admin"}},
			"User admin logged in",
		},
		{
			"XSS {title}",
			[]Context{{Key: "title", Value: "<script>alert(1)</script>"}},
			"XSS &lt;script&gt;alert(1)&lt;/script&gt;",
		},
		{
			"Unknown {missing} placeholder",
			[]Context{{Key: "other", Value: "val"}},
			"Unknown {missing} placeholder",
		},
	}
	for _, tt := range tests {
		got := FormatMessage(tt.message, tt.ctx)
		if got != tt.want {
			t.Fatalf("FormatMessage(%q, ...) = %q, want %q", tt.message, got, tt.want)
		}
	}
}

func TestMessageForKey(t *testing.T) {
	if got := MessageForKey(LoggerPost, "post_created"); got != PostMessages["post_created"] {
		t.Fatalf("MessageForKey(Post, post_created) = %q, want %q", got, PostMessages["post_created"])
	}
	if got := MessageForKey(LoggerUser, "user_logged_in"); got != UserMessages["user_logged_in"] {
		t.Fatalf("MessageForKey(User, user_logged_in) = %q, want %q", got, UserMessages["user_logged_in"])
	}
	if got := MessageForKey("Unknown", "unknown_key"); got != "unknown_key" {
		t.Fatalf("MessageForKey(Unknown, unknown_key) = %q, want %q", got, "unknown_key")
	}
}
