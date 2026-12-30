// SPDX-License-Identifier: AGPL-3.0-or-later

// Package hs is a thin layer over the bindings wit-bindgen-go generates from
// the HyScribe SDK: WordPress's function names, Go types for values, and one
// table of callbacks.
package hs

import (
	"errors"
	"strconv"

	"go.bytecodealliance.org/cm"
	"hyscribe-change-username/internal/hyscribe/sdk/assets"
	"hyscribe-change-username/internal/hyscribe/sdk/auth"
	"hyscribe-change-username/internal/hyscribe/sdk/context"
	"hyscribe-change-username/internal/hyscribe/sdk/guest"
	"hyscribe-change-username/internal/hyscribe/sdk/hooks"
	"hyscribe-change-username/internal/hyscribe/sdk/rewrite"
	"hyscribe-change-username/internal/hyscribe/sdk/superglobals"
	"hyscribe-change-username/internal/hyscribe/sdk/types"
	"hyscribe-change-username/internal/hyscribe/sdk/users"
)

// Value is a PHP value as it crosses the boundary.
type Value = types.Value

func Null() Value           { return Value{F0: types.ValueKindNull} }
func Int(n int64) Value     { return Value{F0: types.ValueKindInt, F1: n} }
func Text(s string) Value   { return Value{F0: types.ValueKindText, F3: s} }
func JSON(raw string) Value { return Value{F0: types.ValueKindJSON, F3: raw} }

// Kinds of a Value.
const (
	KindNull  = types.ValueKindNull
	KindBool  = types.ValueKindBoolean
	KindInt   = types.ValueKindInt
	KindFloat = types.ValueKindFloat
	KindText  = types.ValueKindText
	KindJSON  = types.ValueKindJSON
)

// Callback is a function the host may call back, by its number.
type Callback func(args []Value) (Value, error)

// Plugin is what the component exports. Callbacks is indexed by the numbers
// the plugin passed to the add_* functions, so it must be the same in every
// instance: a fresh instance serves each request and never runs Init again.
type Plugin struct {
	Init      func() error
	Callbacks []Callback
}

type unit = cm.Result[string, struct{}, string]

func result(err error) unit {
	if err != nil {
		return cm.Err[unit](err.Error())
	}
	return cm.OK[unit](struct{}{})
}

func run(f func() error) unit {
	if f == nil {
		return result(nil)
	}
	return result(f())
}

// Export wires the plugin to the component's exports. Call it from init().
func Export(p Plugin) {
	guest.Exports.Init = func() unit { return run(p.Init) }
	guest.Exports.Activate = func() unit { return result(nil) }
	guest.Exports.Deactivate = func() unit { return result(nil) }
	guest.Exports.Uninstall = func() unit { return result(nil) }
	guest.Exports.Upgrade = func(string) unit { return result(nil) }
	guest.Exports.Invoke = func(n uint32, args cm.List[Value]) cm.Result[guest.ValueShape, Value, string] {
		if int(n) >= len(p.Callbacks) {
			return cm.Err[cm.Result[guest.ValueShape, Value, string]]("no callback " + strconv.Itoa(int(n)))
		}
		v, err := p.Callbacks[n](args.Slice())
		if err != nil {
			return cm.Err[cm.Result[guest.ValueShape, Value, string]](err.Error())
		}
		return cm.OK[cm.Result[guest.ValueShape, Value, string]](v)
	}
}

// Why turns an SDK error into the text a callback's error carries.
func Why(e types.SdkError) error {
	if s := e.Denied(); s != nil {
		return errors.New("denied: " + *s)
	}
	if s := e.Invalid(); s != nil {
		return errors.New("invalid: " + *s)
	}
	if s := e.Failed(); s != nil {
		return errors.New("failed: " + *s)
	}
	return errors.New("unknown error")
}

func check[S, T any](r cm.Result[S, T, types.SdkError]) error {
	if e := r.Err(); e != nil {
		return Why(*e)
	}
	return nil
}

func answer[S, T any](r cm.Result[S, T, types.SdkError]) (T, error) {
	if e := r.Err(); e != nil {
		var zero T
		return zero, Why(*e)
	}
	return *r.OK(), nil
}

// AddAction is add_action().
func AddAction(hook string, cb uint32, priority int32, accepted uint32) error {
	return check(hooks.Add(hook, hooks.HookKindAction, cb, priority, accepted))
}

// Get answers a host function by its WordPress name.
func Get(name string, args ...Value) (Value, error) {
	return answer(context.Get(name, cm.ToList(args)))
}

// Is answers a conditional tag, false where the host does not.
func Is(name string, args ...Value) bool {
	ok, err := answer(context.Conditional(name, cm.ToList(args)))
	return err == nil && ok
}

// Can is current_user_can().
func Can(capability string) bool {
	return auth.UserCan(capability, cm.ToList([]Value{}))
}

// PostJSON is wp_unslash( $_POST ) as JSON.
func PostJSON() string {
	raw, _ := answer(superglobals.Post())
	return raw
}

// Referer is $_SERVER['HTTP_REFERER'], empty when absent.
func Referer() string {
	r := superglobals.Server("HTTP_REFERER")
	if e := r.Err(); e != nil {
		return ""
	}
	if val := r.OK().Some(); val != nil {
		return string(val.Slice())
	}
	return ""
}

// Register is wp_register_script() or wp_register_style().
func Register(kind assets.AssetKind, handle, src string, deps []string, version, placement string) error {
	return check(assets.Register(assets.Asset{Kind: kind, Handle: handle, Src: src, Deps: cm.ToList(deps),
		Version: cm.Some(version), Placement: placement}))
}

// Enqueue is wp_enqueue_script() or wp_enqueue_style().
func Enqueue(kind assets.AssetKind, handle string) error { return check(assets.Enqueue(kind, handle)) }

// Localize is wp_localize_script(), l10n a JSON object.
func Localize(handle, name, l10n string) error { return check(assets.Localize(handle, name, l10n)) }

// Script and Style are the asset kinds.
const (
	Script = assets.AssetKindScript
	Style  = assets.AssetKindStyle
)

// CreateNonce is wp_create_nonce( $action ).
func CreateNonce(action string) string { return auth.CreateNonce(action) }

// VerifyNonce is wp_verify_nonce( $nonce, $action ): false for a bad one.
func VerifyNonce(nonce, action string) bool { return auth.VerifyNonce(nonce, action) > 0 }

// SendJSON is wp_send_json( $response ), which ends the request.
func SendJSON(body string) error {
	headers := []rewrite.Header{{"Content-Type", "application/json; charset=UTF-8"}}
	return check(rewrite.Respond(200, cm.ToList(headers), cm.ToList([]byte(body))))
}

// UpdateLogin changes the user's sign in name: between 3 and 60 characters,
// sanitized, unique, the display name and nicename follow where they were
// the old login, and every session of the user ends.
func UpdateLogin(id uint64, login string) (uint64, string, error) {
	r := users.UpdateLogin(id, login)
	if e := r.Err(); e != nil {
		return 0, "", Why(*e)
	}
	inner := *r.OK()
	if uid := inner.OK(); uid != nil {
		return *uid, "", nil
	}
	return 0, *inner.Err(), nil
}
