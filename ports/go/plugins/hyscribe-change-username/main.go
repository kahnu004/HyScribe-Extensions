// SPDX-License-Identifier: AGPL-3.0-or-later

// HyScribe Change Username: Change Username 1.0.3's Ajax handler that lets
// administrators change any WordPress username from the user edit screen.
// The plugin's own logic is in package cu; this file wires it to the host.
package main

import (
	"hyscribe-change-username/cu"
	"hyscribe-change-username/hs"
)

const (
	cbEnqueue uint32 = iota
	cbAjax
)

func main() {}

func init() {
	hs.Export(hs.Plugin{
		Init: register,
		Callbacks: []hs.Callback{
			cbEnqueue: enqueue,
			cbAjax:    ajax,
		},
	})
}

func register() error {
	steps := []func() error{
		func() error { return hs.AddAction("admin_enqueue_scripts", cbEnqueue, 10, 1) },
		func() error { return hs.AddAction("wp_ajax_change_username", cbAjax, 10, 0) },
	}
	for _, step := range steps {
		if err := step(); err != nil {
			return err
		}
	}
	return nil
}

// hostWp adapts the host's calls to the cu.Wp interface.
type hostWp struct{}

func (hostWp) Can(capability string) bool { return hs.Can(capability) }

func (hostWp) VerifyNonce(nonce, action string) bool { return hs.VerifyNonce(nonce, action) }

func (hostWp) UserIDByLogin(login string) uint64 {
	v, err := hs.Get("get_user_by", hs.Text("login"), hs.Text(login))
	if err != nil {
		return 0
	}
	// get_user_by returns false when not found, or a JSON object with ID.
	if v.F0 == hs.KindBool {
		return 0
	}
	if v.F0 == hs.KindJSON {
		// The host returns {"ID":1,...} where ID is a number, not a
		// quoted string, so PostField (which reads strings) cannot
		// extract it. Parse the numeric value directly.
		return cu.JSONIntField(v.F3, "ID")
	}
	// The host might return an int (the ID directly).
	if v.F0 == hs.KindInt && v.F1 > 0 {
		return uint64(v.F1)
	}
	return 0
}

func (hostWp) UpdateLogin(id uint64, login string) (uint64, string, error) {
	return hs.UpdateLogin(id, login)
}

func (hostWp) CreateNonce(action string) string { return hs.CreateNonce(action) }

// enqueue is admin_enqueue_scripts(): the script on user-edit.php and
// profile.php for users who can edit_users. The host passes the page
// hook suffix as the first argument.
func enqueue(args []hs.Value) (hs.Value, error) {
	if !hs.Can("edit_users") {
		return hs.Null(), nil
	}
	// The first argument is the page hook suffix, which is the admin
	// page's file name (e.g. "user-edit.php", "profile.php").
	hook := ""
	if len(args) > 0 && args[0].F0 == hs.KindText {
		hook = args[0].F3
	}
	if hook != "profile.php" && hook != "user-edit.php" {
		return hs.Null(), nil
	}
	if err := hs.Register(hs.Script, "change-username",
		"assets/js/script.min.js", nil, "1.0.3", "true"); err != nil {
		return hs.Null(), nil
	}
	if err := hs.Enqueue(hs.Script, "change-username"); err != nil {
		return hs.Null(), nil
	}
	adminURL, _ := hs.Get("admin_url", hs.Text("admin-ajax.php"))
	nonce := hs.CreateNonce(cu.NonceName)
	l10n := `{"nonce":"` + nonce + `","ajaxurl":"` + cu.EscJSON(fromHostText(adminURL)) + `"}`
	_ = hs.Localize("change-username", "change_username", l10n)
	return hs.Null(), nil
}

// ajax is wp_ajax_change_username(): the Ajax handler that changes a
// user's login through the host's update-login.
func ajax([]hs.Value) (hs.Value, error) {
	post := hs.PostJSON()
	// The host's get_user_by only resolves the current user. On the
	// user-edit page the browser's referer carries the user_id of the
	// user being edited; pass it so HandleAjax can skip the lookup.
	hintUID := cu.ParseUint(cu.QueryParam(hs.Referer(), "user_id"))
	r := cu.HandleAjax(hostWp{}, post, hintUID)
	return hs.Null(), hs.SendJSON(r.JSON())
}

// fromHostText returns the string a host value carries.
func fromHostText(v hs.Value) string {
	switch v.F0 {
	case hs.KindText:
		return v.F3
	case hs.KindJSON:
		return v.F3
	case hs.KindInt:
		return uitoa(uint64(v.F1))
	case hs.KindBool:
		if v.F1 != 0 {
			return "1"
		}
		return ""
	case hs.KindFloat:
		return uitoa(uint64(v.F2))
	}
	return ""
}

func uitoa(n uint64) string {
	if n == 0 {
		return "0"
	}
	var buf [20]byte
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	return string(buf[i:])
}
