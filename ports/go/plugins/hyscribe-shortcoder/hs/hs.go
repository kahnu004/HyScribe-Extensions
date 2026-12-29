// SPDX-License-Identifier: AGPL-3.0-or-later

// Package hs is a thin layer over the bindings wit-bindgen-go generates from
// the HyScribe SDK: WordPress's function names, Go types for values, and one
// table of callbacks.
package hs

import (
	"errors"
	"strconv"

	"go.bytecodealliance.org/cm"
	"hyscribe-shortcoder/internal/hyscribe/sdk/admin"
	"hyscribe-shortcoder/internal/hyscribe/sdk/auth"
	"hyscribe-shortcoder/internal/hyscribe/sdk/content"
	"hyscribe-shortcoder/internal/hyscribe/sdk/context"
	"hyscribe-shortcoder/internal/hyscribe/sdk/guest"
	"hyscribe-shortcoder/internal/hyscribe/sdk/hooks"
	"hyscribe-shortcoder/internal/hyscribe/sdk/meta"
	"hyscribe-shortcoder/internal/hyscribe/sdk/options"
	"hyscribe-shortcoder/internal/hyscribe/sdk/query"
	"hyscribe-shortcoder/internal/hyscribe/sdk/shortcodes"
	"hyscribe-shortcoder/internal/hyscribe/sdk/superglobals"
	"hyscribe-shortcoder/internal/hyscribe/sdk/types"
)

// Value is a PHP value as it crosses the boundary.
type Value = types.Value

func Null() Value           { return Value{F0: types.ValueKindNull} }
func Bool(b bool) Value     { return Value{F0: types.ValueKindBoolean, F1: b2i(b)} }
func Int(n int64) Value     { return Value{F0: types.ValueKindInt, F1: n} }
func Text(s string) Value   { return Value{F0: types.ValueKindText, F3: s} }
func JSON(raw string) Value { return Value{F0: types.ValueKindJSON, F3: raw} }

const (
	KindNull  = types.ValueKindNull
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

type Callback func(args []Value) (Value, error)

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

func run(f func() error) unit {
	if f == nil {
		return result(nil)
	}
	return result(f())
}

func Export(p Plugin) {
	guest.Exports.Init = func() unit { return run(p.Init) }
	guest.Exports.Activate = func() unit { return run(p.Activate) }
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

func AddFilter(hook string, cb uint32, priority int32, accepted uint32) error {
	return check(hooks.Add(hook, hooks.HookKindFilter, cb, priority, accepted))
}

func AddAction(hook string, cb uint32, priority int32, accepted uint32) error {
	return check(hooks.Add(hook, hooks.HookKindAction, cb, priority, accepted))
}

func AddShortcode(tag string, cb uint32) error { return check(shortcodes.Add(tag, cb)) }

func RegisterPostType(name, args string) error { return check(content.RegisterPostType(name, args)) }

func RegisterTaxonomy(name string, objectTypes []string, args string) error {
	return check(content.RegisterTaxonomy(name, cm.ToList(objectTypes), args))
}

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

func AddOption(name string, v Value) error { return check(options.Add(name, v, cm.None[bool]())) }

func UpdateOption(name string, v Value) error {
	return check(options.Update(name, v, cm.None[bool]()))
}

func Get(name string, args ...Value) (Value, error) {
	return answer(context.Get(name, cm.ToList(args)))
}

func Is(name string) bool {
	ok, err := answer(context.Conditional(name, cm.ToList([]Value{})))
	return err == nil && ok
}

func IsErr(name string) (bool, error) {
	return answer(context.Conditional(name, cm.ToList([]Value{})))
}

func Can(capability string) bool {
	return auth.UserCan(capability, cm.ToList([]Value{}))
}

func Server(name string) (string, error) {
	r := superglobals.Server(name)
	if e := r.Err(); e != nil {
		return "", Why(*e)
	}
	o := r.OK()
	if some := o.Some(); some != nil {
		return string(some.Slice()), nil
	}
	return "", nil
}

func PostJSON() string {
	r := superglobals.Post()
	if e := r.Err(); e != nil {
		return ""
	}
	return *r.OK()
}

type Post = query.Post
type Found = query.Found

func Posts(args string) (Found, error) {
	return answer(query.Posts(args))
}

func GetPost(id uint64) (Post, bool) {
	o, err := answer(query.GetPost(id))
	if err != nil || o.Some() == nil {
		return Post{}, false
	}
	return *o.Some(), true
}

func PostMeta(id uint64, key string) []Value {
	list, err := answer(meta.Get(types.ObjectKindPost, id, key))
	if err != nil {
		return nil
	}
	return list.Slice()
}

func AddMenuPage(parent, pageTitle, menuTitle, capability, slug string, cb uint32) error {
	p := cm.None[string]()
	if parent != "" {
		p = cm.Some(parent)
	}
	return check(admin.AddPage(admin.Page{Parent: p, PageTitle: pageTitle, MenuTitle: menuTitle,
		Capability: capability, Slug: slug, Callback: cb, Position: cm.None[int32]()}))
}

func WPDie(message, title string, status uint16) error {
	return check(admin.WpDie(message, title, status))
}

func NonceField(action string) string {
	return `<input type="hidden" id="_wpnonce" name="_wpnonce" value="` + auth.CreateNonce(action) + `" />`
}
