// SPDX-License-Identifier: AGPL-3.0-or-later

package cu

import "testing"

// fakeWp is a test double for the WordPress host.
type fakeWp struct {
	can       bool
	nonces    map[string]string // action -> nonce value
	users     map[string]uint64 // login -> user ID
	updateErr string            // WP_Error code from UpdateLogin
	updateID  uint64
	sdkErr    error
}

func (f *fakeWp) Can(capability string) bool {
	return f.can && capability == "edit_users"
}

func (f *fakeWp) VerifyNonce(nonce, action string) bool {
	expected, ok := f.nonces[action]
	return ok && nonce == expected
}

func (f *fakeWp) UserIDByLogin(login string) uint64 {
	return f.users[login]
}

func (f *fakeWp) UpdateLogin(id uint64, login string) (uint64, string, error) {
	if f.sdkErr != nil {
		return 0, "", f.sdkErr
	}
	if f.updateErr != "" {
		return 0, f.updateErr, nil
	}
	if f.updateID != 0 {
		return f.updateID, "", nil
	}
	return id, "", nil
}

func (f *fakeWp) CreateNonce(action string) string {
	if n, ok := f.nonces[action]; ok {
		return n
	}
	return "new_nonce_123"
}

func defaultWp() *fakeWp {
	return &fakeWp{
		can:    true,
		nonces: map[string]string{NonceName: "valid_nonce"},
		users:  map[string]uint64{"admin": 1, "editor": 2},
	}
}

func TestHandleAjax_Success(t *testing.T) {
	wp := defaultWp()
	post := `{"current_username":"admin","new_username":"newadmin","_ajax_nonce":"valid_nonce"}`
	r := HandleAjax(wp, post, 0)
	if !r.Success {
		t.Fatalf("expected success, got message: %s", r.Message)
	}
	if r.Message != "Username successfully changed to newadmin." {
		t.Errorf("unexpected message: %s", r.Message)
	}
}

func TestHandleAjax_SameUsername(t *testing.T) {
	wp := defaultWp()
	post := `{"current_username":"admin","new_username":"admin","_ajax_nonce":"valid_nonce"}`
	r := HandleAjax(wp, post, 0)
	if !r.Success {
		t.Fatalf("expected success for same username")
	}
	if r.Message != "Username successfully changed to admin." {
		t.Errorf("unexpected message: %s", r.Message)
	}
}

func TestHandleAjax_NoCap(t *testing.T) {
	wp := defaultWp()
	wp.can = false
	post := `{"current_username":"admin","new_username":"newadmin","_ajax_nonce":"valid_nonce"}`
	r := HandleAjax(wp, post, 0)
	if r.Success {
		t.Fatal("expected failure for missing capability")
	}
	if r.Message != "You do not have the required capability to do that." {
		t.Errorf("unexpected message: %s", r.Message)
	}
}

func TestHandleAjax_BadNonce(t *testing.T) {
	wp := defaultWp()
	post := `{"current_username":"admin","new_username":"newadmin","_ajax_nonce":"bad_nonce"}`
	r := HandleAjax(wp, post, 0)
	if r.Success {
		t.Fatal("expected failure for bad nonce")
	}
	if r.Message != "The link you followed has expired." {
		t.Errorf("unexpected message: %s", r.Message)
	}
}

func TestHandleAjax_EmptyFields(t *testing.T) {
	wp := defaultWp()
	for _, post := range []string{
		`{"current_username":"","new_username":"newadmin","_ajax_nonce":"valid_nonce"}`,
		`{"current_username":"admin","new_username":"","_ajax_nonce":"valid_nonce"}`,
		`{"_ajax_nonce":"valid_nonce"}`,
	} {
		r := HandleAjax(wp, post, 0)
		if r.Success {
			t.Errorf("expected failure for empty fields with post=%s", post)
		}
		if r.Message != "Invalid request." {
			t.Errorf("unexpected message for post=%s: %s", post, r.Message)
		}
	}
}

func TestHandleAjax_UnknownUser(t *testing.T) {
	wp := defaultWp()
	post := `{"current_username":"nobody","new_username":"newadmin","_ajax_nonce":"valid_nonce"}`
	r := HandleAjax(wp, post, 0)
	if r.Success {
		t.Fatal("expected failure for unknown user")
	}
	if r.Message != "Invalid request." {
		t.Errorf("unexpected message: %s", r.Message)
	}
}

func TestHandleAjax_ExistingLogin(t *testing.T) {
	wp := defaultWp()
	wp.updateErr = "existing_user_login"
	post := `{"current_username":"admin","new_username":"editor","_ajax_nonce":"valid_nonce"}`
	r := HandleAjax(wp, post, 0)
	if r.Success {
		t.Fatal("expected failure for existing login")
	}
	if r.Message != "editor is already in use." {
		t.Errorf("unexpected message: %s", r.Message)
	}
}

func TestHandleAjax_InvalidUsername(t *testing.T) {
	wp := defaultWp()
	wp.updateErr = "invalid_username"
	post := `{"current_username":"admin","new_username":"bad<user","_ajax_nonce":"valid_nonce"}`
	r := HandleAjax(wp, post, 0)
	if r.Success {
		t.Fatal("expected failure for invalid username")
	}
	if r.Message != "This username is invalid because it uses illegal characters. Please enter a valid username." {
		t.Errorf("unexpected message: %s", r.Message)
	}
}

func TestHandleAjax_IllegalLogin(t *testing.T) {
	wp := defaultWp()
	wp.updateErr = "illegal_user_login"
	post := `{"current_username":"admin","new_username":"www","_ajax_nonce":"valid_nonce"}`
	r := HandleAjax(wp, post, 0)
	if r.Success {
		t.Fatal("expected failure for illegal login")
	}
	if r.Message != "Sorry, that username is not allowed." {
		t.Errorf("unexpected message: %s", r.Message)
	}
}

func TestHandleAjax_SDKError(t *testing.T) {
	wp := defaultWp()
	wp.sdkErr = errTest("denied: not allowed")
	post := `{"current_username":"admin","new_username":"newadmin","_ajax_nonce":"valid_nonce"}`
	r := HandleAjax(wp, post, 0)
	if r.Success {
		t.Fatal("expected failure for SDK error")
	}
	if r.Message != "An error occurred while changing the username." {
		t.Errorf("unexpected message: %s", r.Message)
	}
}

func TestHandleAjax_XSSInUsername(t *testing.T) {
	wp := defaultWp()
	wp.updateErr = "existing_user_login"
	post := `{"current_username":"admin","new_username":"<script>alert(1)</script>","_ajax_nonce":"valid_nonce"}`
	r := HandleAjax(wp, post, 0)
	if r.Message != "&lt;script&gt;alert(1)&lt;/script&gt; is already in use." {
		t.Errorf("XSS not escaped in message: %s", r.Message)
	}
}

func TestHandleAjax_NewNonce(t *testing.T) {
	wp := defaultWp()
	post := `{"current_username":"admin","new_username":"newadmin","_ajax_nonce":"valid_nonce"}`
	r := HandleAjax(wp, post, 0)
	if r.NewNonce != "valid_nonce" {
		t.Errorf("expected new nonce to be returned, got: %s", r.NewNonce)
	}
}

func TestResponse_JSON(t *testing.T) {
	r := Response{Success: true, Message: "OK", NewNonce: "abc"}
	got := r.JSON()
	want := `{"success":true,"message":"OK","new_nonce":"abc"}`
	if got != want {
		t.Errorf("got %s, want %s", got, want)
	}
}

func TestResponse_JSON_Escaping(t *testing.T) {
	r := Response{Success: false, Message: `He said "hello"`, NewNonce: "x"}
	got := r.JSON()
	want := `{"success":false,"message":"He said \"hello\"","new_nonce":"x"}`
	if got != want {
		t.Errorf("got %s, want %s", got, want)
	}
}

func TestPostField(t *testing.T) {
	raw := `{"new_username":"alice","current_username":"bob","_ajax_nonce":"n123"}`
	cases := []struct {
		key, want string
	}{
		{"new_username", "alice"},
		{"current_username", "bob"},
		{"_ajax_nonce", "n123"},
		{"missing", ""},
	}
	for _, c := range cases {
		got := PostField(raw, c.key)
		if got != c.want {
			t.Errorf("PostField(%q, %q) = %q, want %q", raw, c.key, got, c.want)
		}
	}
}

func TestPostField_EscapedValue(t *testing.T) {
	raw := `{"name":"he said \"hi\""}`
	got := PostField(raw, "name")
	if got != `he said "hi"` {
		t.Errorf("got %q", got)
	}
}

func TestPostField_Empty(t *testing.T) {
	if PostField("", "key") != "" {
		t.Error("expected empty for empty input")
	}
	if PostField("{}", "key") != "" {
		t.Error("expected empty for missing key")
	}
}

func TestEscHTML(t *testing.T) {
	cases := []struct{ in, want string }{
		{"hello", "hello"},
		{"<b>bold</b>", "&lt;b&gt;bold&lt;/b&gt;"},
		{`"quotes" & 'apos'`, `&quot;quotes&quot; &amp; &#039;apos&#039;`},
	}
	for _, c := range cases {
		got := EscHTML(c.in)
		if got != c.want {
			t.Errorf("EscHTML(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}

func TestPostField_ControlChars(t *testing.T) {
	raw := `{"key":"tab\there"}`
	got := PostField(raw, "key")
	if got != "tab\there" {
		t.Errorf("got %q", got)
	}
}

func TestPostField_NonStringValue(t *testing.T) {
	// Numbers and nulls are not string values; PostField returns "".
	if PostField(`{"key":123}`, "key") != "" {
		t.Error("expected empty for numeric value")
	}
	if PostField(`{"key":null}`, "key") != "" {
		t.Error("expected empty for null value")
	}
	if PostField(`{"key":true}`, "key") != "" {
		t.Error("expected empty for boolean value")
	}
}

func TestPostField_NoColon(t *testing.T) {
	if PostField(`{"key" "value"}`, "key") != "" {
		t.Error("expected empty for missing colon")
	}
}

func TestPostField_BackslashOther(t *testing.T) {
	// A backslash followed by an unrecognized character keeps both.
	raw := `{"key":"a\bc"}`
	got := PostField(raw, "key")
	if got != "a\\bc" {
		t.Errorf("got %q", got)
	}
}

func TestPostField_SlashEscape(t *testing.T) {
	raw := `{"key":"a\/b"}`
	got := PostField(raw, "key")
	if got != "a/b" {
		t.Errorf("got %q", got)
	}
}

func TestPostField_EmptyValue(t *testing.T) {
	raw := `{"key":""}`
	got := PostField(raw, "key")
	if got != "" {
		t.Errorf("got %q, want empty", got)
	}
}

func TestPostField_UnterminatedString(t *testing.T) {
	got := PostField(`{"key":"unterminated}`, "key")
	// Returns what it read up to the end of input.
	if got != "unterminated}" {
		t.Errorf("got %q", got)
	}
}

func TestEscJSON(t *testing.T) {
	cases := []struct{ in, want string }{
		{"hello", "hello"},
		{`say "hi"`, `say \"hi\"`},
		{"back\\slash", `back\\slash`},
		{"line\nbreak", `line\nbreak`},
		{"tab\there", `tab\there`},
		{"cr\rhere", `cr\rhere`},
		{"\x01\x1f", `\u0001\u001f`},
	}
	for _, c := range cases {
		got := escJSON(c.in)
		if got != c.want {
			t.Errorf("escJSON(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}

func TestErrorMessage_UnknownCode(t *testing.T) {
	got := errorMessage("some_unknown_code", "user")
	if got != "Username must be between 3 and 60 characters long." {
		t.Errorf("unexpected message: %s", got)
	}
}

func TestJSONIntField(t *testing.T) {
	cases := []struct {
		raw, key string
		want     uint64
	}{
		{`{"ID":1,"name":"a"}`, "ID", 1},
		{`{"ID":42}`, "ID", 42},
		{`{"ID":0}`, "ID", 0},
		{`{"other":1}`, "ID", 0},
		{`{}`, "ID", 0},
		{`{"ID":"1"}`, "ID", 0}, // quoted string, not a number
		{`{"ID":123,"count":5}`, "count", 5},
		{`{"ID": 99 }`, "ID", 99}, // whitespace around value
	}
	for _, c := range cases {
		got := JSONIntField(c.raw, c.key)
		if got != c.want {
			t.Errorf("JSONIntField(%q, %q) = %d, want %d", c.raw, c.key, got, c.want)
		}
	}
}

func TestHandleAjax_HintUserID(t *testing.T) {
	wp := defaultWp()
	// "other" is not in the users map, so UserIDByLogin would return 0.
	// The hint user ID bypasses the lookup.
	post := `{"current_username":"other","new_username":"renamed","_ajax_nonce":"valid_nonce"}`
	r := HandleAjax(wp, post, 42)
	if !r.Success {
		t.Fatalf("expected success with hint user ID, got: %s", r.Message)
	}
	if r.Message != "Username successfully changed to renamed." {
		t.Errorf("unexpected message: %s", r.Message)
	}
}

func TestHandleAjax_HintZeroFallsBack(t *testing.T) {
	wp := defaultWp()
	post := `{"current_username":"admin","new_username":"newadmin","_ajax_nonce":"valid_nonce"}`
	r := HandleAjax(wp, post, 0)
	if !r.Success {
		t.Fatalf("expected success with fallback lookup, got: %s", r.Message)
	}
}

func TestQueryParam(t *testing.T) {
	cases := []struct {
		url, key, want string
	}{
		{"http://example.com/page?user_id=2", "user_id", "2"},
		{"http://example.com/page?a=1&user_id=42&b=3", "user_id", "42"},
		{"http://example.com/page?user_id=2&user_id=3", "user_id", "2"},
		{"http://example.com/page?other=5", "user_id", ""},
		{"http://example.com/page", "user_id", ""},
		{"", "user_id", ""},
		{"?user_id=7", "user_id", "7"},
	}
	for _, c := range cases {
		got := QueryParam(c.url, c.key)
		if got != c.want {
			t.Errorf("QueryParam(%q, %q) = %q, want %q", c.url, c.key, got, c.want)
		}
	}
}

func TestParseUint(t *testing.T) {
	cases := []struct {
		in   string
		want uint64
	}{
		{"0", 0},
		{"1", 1},
		{"42", 42},
		{"123456789", 123456789},
		{"", 0},
		{"abc", 0},
		{"12x", 0},
	}
	for _, c := range cases {
		got := ParseUint(c.in)
		if got != c.want {
			t.Errorf("ParseUint(%q) = %d, want %d", c.in, got, c.want)
		}
	}
}

type errTest string

func (e errTest) Error() string { return string(e) }
