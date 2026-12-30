// SPDX-License-Identifier: AGPL-3.0-or-later

// Package hs is a thin layer over the bindings wit-bindgen-go generates from
// the HyScribe SDK: WordPress's function names, Go types for values, and one
// table of callbacks.
package hs

import (
	"errors"
	"strconv"

	"go.bytecodealliance.org/cm"
	"hyscribe-flexy-breadcrumb/internal/hyscribe/sdk/admin"
	"hyscribe-flexy-breadcrumb/internal/hyscribe/sdk/assets"
	"hyscribe-flexy-breadcrumb/internal/hyscribe/sdk/auth"
	"hyscribe-flexy-breadcrumb/internal/hyscribe/sdk/context"
	"hyscribe-flexy-breadcrumb/internal/hyscribe/sdk/guest"
	"hyscribe-flexy-breadcrumb/internal/hyscribe/sdk/hooks"
	"hyscribe-flexy-breadcrumb/internal/hyscribe/sdk/options"
	"hyscribe-flexy-breadcrumb/internal/hyscribe/sdk/shortcodes"
	"hyscribe-flexy-breadcrumb/internal/hyscribe/sdk/types"
)

// Value is a PHP value as it crosses the boundary.
type Value = types.Value

func Null() Value           { return Value{F0: types.ValueKindNull} }
func Bool(b bool) Value     { return Value{F0: types.ValueKindBoolean, F1: b2i(b)} }
func Int(n int64) Value     { return Value{F0: types.ValueKindInt, F1: n} }
func Float(f float64) Value { return Value{F0: types.ValueKindFloat, F2: f} }
func Text(s string) Value   { return Value{F0: types.ValueKindText, F3: s} }
func JSON(raw string) Value { return Value{F0: types.ValueKindJSON, F3: raw} }

// Kinds of a Value.
const (
	KindBool  = types.ValueKindBoolean
	KindInt   = types.ValueKindInt
	KindFloat = types.ValueKindFloat
	KindText  = types.ValueKindText
	KindJSON  = types.ValueKindJSON
)

func b2i(b bool) int64 {
	if b {
		return 1
	}
	return 0
}

// Callback is a function the host may call back, by its number.
type Callback func(args []Value) (Value, error)

// Plugin is what the component exports.
type Plugin struct {
	Init      func() error
	Activate  func() error
	Callbacks []Callback
}

type unit = cm.Result[string, struct{}, string]

func result(err error) unit {
	if err != nil {
		return cm.Err[unit](err.Error())
	}
	return cm.OK[unit](struct{}{})
}

// Export wires the plugin to the component's exports. Call it from init().
func Export(p Plugin) {
	guest.Exports.Init = func() unit { return result(p.Init()) }
	guest.Exports.Activate = func() unit { return result(p.Activate()) }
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

// AddFilter is add_filter().
func AddFilter(hook string, cb uint32, priority int32, accepted uint32) error {
	return check(hooks.Add(hook, hooks.HookKindFilter, cb, priority, accepted))
}

// AddAction is add_action().
func AddAction(hook string, cb uint32, priority int32, accepted uint32) error {
	return check(hooks.Add(hook, hooks.HookKindAction, cb, priority, accepted))
}

// AddShortcode is add_shortcode().
func AddShortcode(tag string, cb uint32) error { return check(shortcodes.Add(tag, cb)) }

// GetOption is get_option(): ok is false when the option does not exist.
func GetOption(name string) (v Value, ok bool, err error) {
	r := options.Get(name)
	if e := r.Err(); e != nil {
		return v, false, Why(*e)
	}
	o := r.OK()
	if some := o.Some(); some != nil {
		return *some, true, nil
	}
	return v, false, nil
}

// AddOption is add_option() with autoload off.
func AddOption(name string, v Value) error { return check(options.Add(name, v, cm.Some(false))) }

// UpdateOption is update_option().
func UpdateOption(name string, v Value) error {
	return check(options.Update(name, v, cm.None[bool]()))
}

// DeleteOption is delete_option().
func DeleteOption(name string) error { return check(options.Delete(name)) }

// Is answers a conditional tag such as is_singular.
func Is(name string, args ...Value) bool {
	r := context.Conditional(name, cm.ToList(args))
	if r.Err() != nil {
		return false
	}
	return *r.OK()
}

// Get answers a host function by its WordPress name.
func Get(name string, args ...Value) (Value, error) {
	r := context.Get(name, cm.ToList(args))
	if e := r.Err(); e != nil {
		return Value{}, Why(*e)
	}
	return *r.OK(), nil
}

// Can is current_user_can().
func Can(capability string) bool { return auth.UserCan(capability, cm.ToList([]Value{})) }

// Asset kinds.
const (
	Script = assets.AssetKindScript
	Style  = assets.AssetKindStyle
)

// Enqueue is wp_enqueue_script() or wp_enqueue_style() of a file in public/.
func Enqueue(kind assets.AssetKind, handle, src, version, placement string) error {
	a := assets.Asset{
		Kind: kind, Handle: handle, Src: src,
		Deps: cm.ToList([]string{}), Version: cm.Some(version), Placement: placement,
	}
	if err := check(assets.Register(a)); err != nil {
		return err
	}
	return check(assets.Enqueue(kind, handle))
}

// AddInlineStyle is wp_add_inline_style().
func AddInlineStyle(handle, data string) error {
	return check(assets.AddInline(assets.AssetKindStyle, handle, data, false))
}

// AddMenuPage is add_menu_page().
func AddMenuPage(pageTitle, menuTitle, capability, slug string, cb uint32, icon string, position int32) error {
	return check(admin.AddPage(admin.Page{
		Parent: cm.None[string](), PageTitle: pageTitle, MenuTitle: menuTitle,
		Capability: capability, Slug: slug, Callback: cb, Icon: icon, Position: cm.Some(position),
	}))
}

// RegisterSetting is register_setting() with a sanitize callback.
func RegisterSetting(group, name, args string, sanitize uint32) error {
	return check(admin.RegisterSetting(group, name, args, cm.Some(sanitize)))
}

// SettingsFields is what settings_fields( $group ) prints.
func SettingsFields(group string) (string, error) {
	r := admin.SettingsFields(group)
	if e := r.Err(); e != nil {
		return "", Why(*e)
	}
	return string(r.OK().Slice()), nil
}
