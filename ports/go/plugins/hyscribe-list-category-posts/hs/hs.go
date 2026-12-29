// SPDX-License-Identifier: AGPL-3.0-or-later

// Package hs is a thin layer over the bindings wit-bindgen-go generates from
// the HyScribe SDK: WordPress's function names, Go types for values, and one
// table of callbacks.
package hs

import (
	"errors"
	"strconv"

	"go.bytecodealliance.org/cm"
	"hyscribe-list-category-posts/internal/hyscribe/sdk/admin"
	"hyscribe-list-category-posts/internal/hyscribe/sdk/assets"
	"hyscribe-list-category-posts/internal/hyscribe/sdk/attachments"
	"hyscribe-list-category-posts/internal/hyscribe/sdk/auth"
	"hyscribe-list-category-posts/internal/hyscribe/sdk/context"
	"hyscribe-list-category-posts/internal/hyscribe/sdk/guest"
	"hyscribe-list-category-posts/internal/hyscribe/sdk/hooks"
	"hyscribe-list-category-posts/internal/hyscribe/sdk/meta"
	"hyscribe-list-category-posts/internal/hyscribe/sdk/options"
	"hyscribe-list-category-posts/internal/hyscribe/sdk/query"
	"hyscribe-list-category-posts/internal/hyscribe/sdk/shortcodes"
	"hyscribe-list-category-posts/internal/hyscribe/sdk/superglobals"
	"hyscribe-list-category-posts/internal/hyscribe/sdk/types"
	"hyscribe-list-category-posts/internal/hyscribe/sdk/widgets"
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

// Callback is a function the host may call back, by its number.
type Callback func(args []Value) (Value, error)

// Plugin is what the component exports. Callbacks is indexed by the numbers
// the plugin passed to the add_* functions, so it must be the same in every
// instance: a fresh instance serves each request and never runs Init again.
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

// Export wires the plugin to the component's exports. Call it from init().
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

// AddOption is add_option(), which leaves an option that exists as it is.
func AddOption(name string, v Value) error { return check(options.Add(name, v, cm.None[bool]())) }

// UpdateOption is update_option().
func UpdateOption(name string, v Value) error {
	return check(options.Update(name, v, cm.None[bool]()))
}

// Get answers a host function by its WordPress name.
func Get(name string, args ...Value) (Value, error) {
	return answer(context.Get(name, cm.ToList(args)))
}

// Is is a conditional tag check (is_singular, is_home, etc.).
func Is(name string) bool {
	ok, err := answer(context.Conditional(name, cm.ToList([]Value{})))
	return err == nil && ok
}

// IsErr is like Is but returns the error if the host refuses.
func IsErr(name string) (bool, error) {
	return answer(context.Conditional(name, cm.ToList([]Value{})))
}

// Can is current_user_can().
func Can(capability string) bool {
	return auth.UserCan(capability, cm.ToList([]Value{}))
}

// Server is $_SERVER[ $name ], "" when it is not set.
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

// PostJSON is wp_unslash( $_POST ) as JSON.
func PostJSON() string {
	r := superglobals.Post()
	if e := r.Err(); e != nil {
		return ""
	}
	return *r.OK()
}

// Post is a WP_Post from the query interface.
type Post = query.Post

// Found is the result of a WP_Query.
type Found = query.Found

// Posts is new WP_Query( $args ), args as JSON.
func Posts(args string) (Found, error) {
	return answer(query.Posts(args))
}

// GetPost is get_post( $id ).
func GetPost(id uint64) (Post, bool) {
	o, err := answer(query.GetPost(id))
	if err != nil || o.Some() == nil {
		return Post{}, false
	}
	return *o.Some(), true
}

// PostMeta is get_post_meta( $id, $key ): every value.
func PostMeta(id uint64, key string) []Value {
	list, err := answer(meta.Get(types.ObjectKindPost, id, key))
	if err != nil {
		return nil
	}
	return list.Slice()
}

// ThumbnailID is get_post_thumbnail_id( $post ): 0 for none.
func ThumbnailID(postID uint64) uint64 {
	id, err := answer(attachments.ThumbnailID(postID))
	if err != nil {
		return 0
	}
	return id
}

// AttachmentImage is wp_get_attachment_image( $id, $size, false, $attr ).
func AttachmentImage(id uint64, size Value, attrJSON string) string {
	s, err := answer(attachments.Image(id, size, attrJSON))
	if err != nil {
		return ""
	}
	return s
}

// AddOptionsPage is add_options_page().
func AddOptionsPage(pageTitle, menuTitle, capability, slug string, cb uint32) error {
	return check(admin.AddPage(admin.Page{
		Parent: cm.Some("options-general.php"), PageTitle: pageTitle, MenuTitle: menuTitle,
		Capability: capability, Slug: slug, Callback: cb, Position: cm.None[int32](),
	}))
}

// WPDie is wp_die() in a load- action of one of the plugin's pages.
func WPDie(message, title string, status uint16) error {
	return check(admin.WpDie(message, title, status))
}

// NonceField is wp_nonce_field() as an HTML hidden input.
func NonceField(action string) string {
	return `<input type="hidden" id="_wpnonce" name="_wpnonce" value="` + auth.CreateNonce(action) + `" />`
}

// Register is wp_register_script() or wp_register_style().
func Register(kind assets.AssetKind, handle, src string, deps []string, version, placement string) error {
	return check(assets.Register(assets.Asset{Kind: kind, Handle: handle, Src: src, Deps: cm.ToList(deps),
		Version: cm.Some(version), Placement: placement}))
}

// Enqueue is wp_enqueue_script() or wp_enqueue_style().
func Enqueue(kind assets.AssetKind, handle string) error { return check(assets.Enqueue(kind, handle)) }

// Script and Style are the asset kinds.
const (
	Script = assets.AssetKindScript
	Style  = assets.AssetKindStyle
)

// RegisterWidget is register_widget() (SDK 0.9).
func RegisterWidget(idBase, name, className, description string, render uint32) error {
	return check(widgets.Register(idBase, name, className, description, render))
}
