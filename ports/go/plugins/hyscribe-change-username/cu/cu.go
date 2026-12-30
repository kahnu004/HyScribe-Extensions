// SPDX-License-Identifier: AGPL-3.0-or-later

// Package cu is the pure logic of HyScribe Change Username: it parses the
// Ajax request, calls the host to change the login, and builds the JSON
// response. Nothing here imports the generated bindings, so go test runs
// it natively.
package cu

import "strings"

// Wp is what the plugin asks the host.
type Wp interface {
	// Can is current_user_can().
	Can(capability string) bool
	// VerifyNonce checks the Ajax nonce.
	VerifyNonce(nonce, action string) bool
	// UserIDByLogin returns the user ID for a login, or 0 if not found.
	UserIDByLogin(login string) uint64
	// UpdateLogin changes the user's sign in name. It returns the user ID on
	// success, or a WP_Error code on failure (like "existing_user_login").
	UpdateLogin(id uint64, login string) (uint64, string, error)
	// CreateNonce makes a fresh nonce for the given action.
	CreateNonce(action string) string
}

// NonceName is the action the nonce protects.
const NonceName = "change_username"

// EscHTML escapes a string for safe HTML output.
func EscHTML(s string) string {
	var b strings.Builder
	for _, c := range s {
		switch c {
		case '&':
			b.WriteString("&amp;")
		case '<':
			b.WriteString("&lt;")
		case '>':
			b.WriteString("&gt;")
		case '"':
			b.WriteString("&quot;")
		case '\'':
			b.WriteString("&#039;")
		default:
			b.WriteRune(c)
		}
	}
	return b.String()
}

// EscJSON escapes a string for embedding in a JSON string literal.
func EscJSON(s string) string {
	var b strings.Builder
	for _, c := range s {
		switch c {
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
			if c < 0x20 {
				b.WriteString(`\u00`)
				b.WriteByte("0123456789abcdef"[c>>4])
				b.WriteByte("0123456789abcdef"[c&0xf])
			} else {
				b.WriteRune(c)
			}
		}
	}
	return b.String()
}

// Response is the Ajax response JSON.
type Response struct {
	Success  bool
	Message  string
	NewNonce string
}

// JSON encodes the response as a JSON string.
func (r Response) JSON() string {
	success := "false"
	if r.Success {
		success = "true"
	}
	return `{"success":` + success + `,"message":"` + EscJSON(r.Message) + `","new_nonce":"` + EscJSON(r.NewNonce) + `"}`
}

// PostField reads a string field from a simple JSON object.
// It handles only flat string values, which is all $_POST holds.
func PostField(raw, key string) string {
	// Look for "key":"value" in the JSON object.
	needle := `"` + key + `"`
	i := strings.Index(raw, needle)
	if i < 0 {
		return ""
	}
	rest := raw[i+len(needle):]
	// Skip optional whitespace and colon.
	rest = strings.TrimLeft(rest, " \t\n\r")
	if len(rest) == 0 || rest[0] != ':' {
		return ""
	}
	rest = strings.TrimLeft(rest[1:], " \t\n\r")
	if len(rest) == 0 || rest[0] != '"' {
		return ""
	}
	// Read the string value.
	rest = rest[1:]
	var b strings.Builder
	for len(rest) > 0 {
		c := rest[0]
		if c == '"' {
			return b.String()
		}
		if c == '\\' && len(rest) > 1 {
			switch rest[1] {
			case '"', '\\', '/':
				b.WriteByte(rest[1])
			case 'n':
				b.WriteByte('\n')
			case 'r':
				b.WriteByte('\r')
			case 't':
				b.WriteByte('\t')
			default:
				b.WriteByte(c)
				b.WriteByte(rest[1])
			}
			rest = rest[2:]
			continue
		}
		b.WriteByte(c)
		rest = rest[1:]
	}
	return b.String()
}

// JSONIntField reads an unquoted numeric field from a JSON object.
// It returns 0 when the key is missing or the value is not a positive integer.
func JSONIntField(raw, key string) uint64 {
	needle := `"` + key + `"`
	i := strings.Index(raw, needle)
	if i < 0 {
		return 0
	}
	rest := raw[i+len(needle):]
	rest = strings.TrimLeft(rest, " \t\n\r")
	if len(rest) == 0 || rest[0] != ':' {
		return 0
	}
	rest = strings.TrimLeft(rest[1:], " \t\n\r")
	var id uint64
	for len(rest) > 0 && rest[0] >= '0' && rest[0] <= '9' {
		id = id*10 + uint64(rest[0]-'0')
		rest = rest[1:]
	}
	return id
}

// QueryParam reads the first value of a key from a URL query string.
// It accepts a full URL or just the query part.
func QueryParam(url, key string) string {
	// Find the query string after '?'.
	if i := strings.IndexByte(url, '?'); i >= 0 {
		url = url[i+1:]
	} else {
		return ""
	}
	needle := key + "="
	for url != "" {
		// Find the next parameter.
		param := url
		if i := strings.IndexByte(url, '&'); i >= 0 {
			param = url[:i]
			url = url[i+1:]
		} else {
			url = ""
		}
		if strings.HasPrefix(param, needle) {
			return param[len(needle):]
		}
	}
	return ""
}

// ParseUint parses a decimal string into a uint64, returning 0 on failure.
func ParseUint(s string) uint64 {
	if s == "" {
		return 0
	}
	var n uint64
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return 0
		}
		n = n*10 + uint64(s[i]-'0')
	}
	return n
}

// HandleAjax processes the Ajax request to change a username.
// hintUserID, when positive, is used instead of looking up the old username;
// the host's get_user_by only resolves the current user, so the caller
// passes the user_id from the HTTP referer on the user-edit page.
func HandleAjax(wp Wp, postJSON string, hintUserID uint64) Response {
	newNonce := wp.CreateNonce(NonceName)

	// Check capability.
	if !wp.Can("edit_users") {
		return Response{
			Message:  "You do not have the required capability to do that.",
			NewNonce: newNonce,
		}
	}

	// Verify nonce.
	nonce := PostField(postJSON, "_ajax_nonce")
	if !wp.VerifyNonce(nonce, NonceName) {
		return Response{
			Message:  "The link you followed has expired.",
			NewNonce: newNonce,
		}
	}

	// Read and validate the submitted usernames.
	newUsername := strings.TrimSpace(PostField(postJSON, "new_username"))
	oldUsername := strings.TrimSpace(PostField(postJSON, "current_username"))
	if newUsername == "" || oldUsername == "" {
		return Response{
			Message:  "Invalid request.",
			NewNonce: newNonce,
		}
	}

	// Get the user ID: prefer the hint (from the referer's user_id on the
	// user-edit page), fall back to a login lookup (works for the current
	// user on the profile page).
	userID := hintUserID
	if userID == 0 {
		userID = wp.UserIDByLogin(oldUsername)
	}
	if userID == 0 {
		return Response{
			Message:  "Invalid request.",
			NewNonce: newNonce,
		}
	}

	// If the username has not changed, succeed immediately.
	if newUsername == oldUsername {
		return Response{
			Success:  true,
			Message:  "Username successfully changed to " + EscHTML(newUsername) + ".",
			NewNonce: newNonce,
		}
	}

	// Change the username through the host.
	_, wpErr, err := wp.UpdateLogin(userID, newUsername)
	if err != nil {
		return Response{
			Message:  "An error occurred while changing the username.",
			NewNonce: newNonce,
		}
	}
	if wpErr != "" {
		msg := errorMessage(wpErr, newUsername)
		return Response{
			Message:  msg,
			NewNonce: newNonce,
		}
	}

	return Response{
		Success:  true,
		Message:  "Username successfully changed to " + EscHTML(newUsername) + ".",
		NewNonce: newNonce,
	}
}

// errorMessage translates a WP_Error code from update-login into the same
// message the PHP plugin shows.
func errorMessage(code, username string) string {
	switch code {
	case "existing_user_login":
		return EscHTML(username) + " is already in use."
	case "invalid_username":
		return "This username is invalid because it uses illegal characters. Please enter a valid username."
	case "illegal_user_login":
		return "Sorry, that username is not allowed."
	default:
		return "Username must be between 3 and 60 characters long."
	}
}
