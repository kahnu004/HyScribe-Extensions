// SPDX-License-Identifier: AGPL-3.0-or-later

// Package hs is a thin layer over the bindings wit-bindgen-go generates from
// the HyScribe SDK: WordPress's function names, Go types for values, and one
// table of callbacks.
package hs

import (
	"errors"
	"strconv"

	"go.bytecodealliance.org/cm"
	"hyscribe-export-all-urls/internal/hyscribe/sdk/admin"
	"hyscribe-export-all-urls/internal/hyscribe/sdk/assets"
	"hyscribe-export-all-urls/internal/hyscribe/sdk/auth"
	"hyscribe-export-all-urls/internal/hyscribe/sdk/clock"
	"hyscribe-export-all-urls/internal/hyscribe/sdk/context"
	"hyscribe-export-all-urls/internal/hyscribe/sdk/cron"
	"hyscribe-export-all-urls/internal/hyscribe/sdk/db"
	"hyscribe-export-all-urls/internal/hyscribe/sdk/guest"
	"hyscribe-export-all-urls/internal/hyscribe/sdk/hooks"
	"hyscribe-export-all-urls/internal/hyscribe/sdk/meta"
	"hyscribe-export-all-urls/internal/hyscribe/sdk/options"
	"hyscribe-export-all-urls/internal/hyscribe/sdk/rest"
	"hyscribe-export-all-urls/internal/hyscribe/sdk/superglobals"
	"hyscribe-export-all-urls/internal/hyscribe/sdk/types"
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
	Init, Activate, Deactivate func() error
	Upgrade                    func(string) error
	Uninstall                  func() error
	Callbacks                  []Callback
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
	guest.Exports.Deactivate = func() unit { return run(p.Deactivate) }
	guest.Exports.Uninstall = func() unit { return run(p.Uninstall) }
	guest.Exports.Upgrade = func(prev string) unit {
		if p.Upgrade == nil {
			return result(nil)
		}
		return result(p.Upgrade(prev))
	}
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

// Hooks

// AddFilter is add_filter().
func AddFilter(hook string, cb uint32, priority int32, accepted uint32) error {
	return check(hooks.Add(hook, hooks.HookKindFilter, cb, priority, accepted))
}

// AddAction is add_action().
func AddAction(hook string, cb uint32, priority int32, accepted uint32) error {
	return check(hooks.Add(hook, hooks.HookKindAction, cb, priority, accepted))
}

// Options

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

// DeleteOption is delete_option().
func DeleteOption(name string) error { return check(options.Delete(name)) }

// Context

// Get answers a host function by its WordPress name.
func Get(name string, args ...Value) (Value, error) {
	return answer(context.Get(name, cm.ToList(args)))
}

// Superglobals

// PostJSON is $_POST as JSON, unslashed.
func PostJSON() string {
	raw, _ := answer(superglobals.Post())
	return raw
}

// Server is $_SERVER[ $name ], "" where it is not set.
func Server(name string) string {
	o, err := answer(superglobals.Server(name))
	if err != nil || o.Some() == nil {
		return ""
	}
	return string(o.Some().Slice())
}

// Auth

// Can is current_user_can( $capability, ...$args ).
func Can(capability string, args ...Value) bool {
	return auth.UserCan(capability, cm.ToList(args))
}

// CurrentUser is get_current_user_id().
func CurrentUser() int64 { return int64(auth.CurrentUser()) }

// CreateNonce is wp_create_nonce( $action ) of the current user.
func CreateNonce(action string) string { return auth.CreateNonce(action) }

// VerifyNonce is wp_verify_nonce( $nonce, $action ): false for a bad one.
func VerifyNonce(nonce, action string) bool { return auth.VerifyNonce(nonce, action) > 0 }

// Clock

// CurrentTimeMySQL is current_time('mysql', true) (GMT).
func CurrentTimeMySQL() string {
	v, err := answer(clock.CurrentTime("mysql", true))
	if err != nil {
		return ""
	}
	return v.F3
}

// Time is time() from the host.
func Time() int64 {
	v, err := answer(clock.CurrentTime("timestamp", true))
	if err != nil {
		return 0
	}
	return v.F1
}

// Admin

// AddMenuPage is add_menu_page() with no parent, add_submenu_page() with one.
func AddMenuPage(parent, pageTitle, menuTitle, capability, slug string, cb uint32, icon string) error {
	p := cm.None[string]()
	if parent != "" {
		p = cm.Some(parent)
	}
	return check(admin.AddPage(admin.Page{Parent: p, PageTitle: pageTitle, MenuTitle: menuTitle,
		Capability: capability, Slug: slug, Callback: cb, Icon: icon, Position: cm.None[int32]()}))
}

// AddDashboardWidget is wp_add_dashboard_widget().
func AddDashboardWidget(id, name string, cb uint32, capability, ctx, priority string) error {
	return check(admin.AddDashboardWidget(id, name, cb, capability, ctx, priority))
}

// RegisterSetting is register_setting() with a sanitize callback.
func RegisterSetting(group, name string, sanitize uint32) error {
	return check(admin.RegisterSetting(group, name, "{}", cm.Some(sanitize)))
}

// SettingsFields is what settings_fields( $group ) prints.
func SettingsFields(group string) string {
	out, err := answer(admin.SettingsFields(group))
	if err != nil {
		return ""
	}
	return string(out.Slice())
}

// WPDie is wp_die() in a load- action of one of the plugin's pages.
func WPDie(message, title string, status uint16) error {
	return check(admin.WpDie(message, title, status))
}

// Database

// Table is $wpdb->prefix + name.
func Table(name string) string {
	p, _ := answer(db.Prefix())
	return p + name
}

// CharsetCollate is $wpdb->get_charset_collate().
func CharsetCollate() string {
	cc, _ := answer(db.CharsetCollate())
	return cc
}

// DBDelta is dbDelta( $sql ).
func DBDelta(sql string) error {
	return check(db.Delta(sql))
}

// DropTable is DROP TABLE IF EXISTS $table.
func DropTable(name string) error {
	return check(db.DropTable(name))
}

// Row is a result row: column name to text, "" for NULL.
type Row map[string]string

// Query is $wpdb->prepare() and get_results() in one: the statement and its
// values stay apart, so a value never becomes SQL text.
func Query(sql string, args ...Value) ([]Row, uint64, error) {
	piece := db.Piece{F0: sql, F1: cm.Some(cm.ToList(args))}
	r := db.Query(cm.ToList([]db.Piece{piece}))
	if e := r.Err(); e != nil {
		return nil, 0, Why(*e)
	}
	a := r.OK()
	if msg := a.F5.Some(); msg != nil {
		return nil, 0, errors.New(*msg)
	}
	cols := a.F1.Slice()
	var rows []Row
	for _, raw := range a.F2.Slice() {
		row := Row{}
		for i, cell := range raw.Slice() {
			if v := cell.Some(); v != nil {
				row[cols[i]] = string(v.Slice())
			}
		}
		rows = append(rows, row)
	}
	return rows, a.F4, nil
}

// QueryNoArgs runs a statement with no bound parameters.
func QueryNoArgs(sql string) ([]Row, uint64, error) {
	piece := db.Piece{F0: sql, F1: cm.None[cm.List[Value]]()}
	r := db.Query(cm.ToList([]db.Piece{piece}))
	if e := r.Err(); e != nil {
		return nil, 0, Why(*e)
	}
	a := r.OK()
	if msg := a.F5.Some(); msg != nil {
		return nil, 0, errors.New(*msg)
	}
	cols := a.F1.Slice()
	var rows []Row
	for _, raw := range a.F2.Slice() {
		row := Row{}
		for i, cell := range raw.Slice() {
			if v := cell.Some(); v != nil {
				row[cols[i]] = string(v.Slice())
			}
		}
		rows = append(rows, row)
	}
	return rows, a.F4, nil
}

// REST

// RegisterRoute is register_rest_route().
func RegisterRoute(namespace, path string, methods []string, cb, permission uint32, args string) error {
	return check(rest.Register(rest.Route{Namespace: namespace, Path: path, Methods: cm.ToList(methods),
		Callback: cb, Permission: permission, Args: args}))
}

// Response is new WP_REST_Response; data is JSON.
func Response(status int, data string) Value {
	return JSON(`{"status":` + strconv.Itoa(status) + `,"headers":{},"data":` + data + `}`)
}

// Cron

// Schedule is wp_schedule_event(), or wp_schedule_single_event() with no
// recurrence; Unschedule is wp_clear_scheduled_hook().
func Schedule(ts int64, recurrence, hook string, args ...Value) error {
	r := cm.None[string]()
	if recurrence != "" {
		r = cm.Some(recurrence)
	}
	return check(cron.Schedule(ts, r, hook, cm.ToList(args)))
}

func Unschedule(hook string) { _, _ = answer(cron.Unschedule(hook, cm.ToList([]Value(nil)))) }

func NextScheduled(hook string) int64 {
	o := cron.Next(hook, cm.ToList([]Value(nil)))
	if v := o.Some(); v != nil {
		return *v
	}
	return 0
}

// User Meta

// UserMeta returns a single user meta value, "" if not found.
func UserMeta(userID int64, key string) string {
	r := meta.Get(types.ObjectKindUser, uint64(userID), key)
	if e := r.Err(); e != nil {
		return ""
	}
	list := r.OK().Slice()
	if len(list) == 0 {
		return ""
	}
	v := list[0]
	if v.F0 == KindText || v.F0 == KindJSON {
		return v.F3
	}
	return ""
}

// Admin Bar

// AddBarNode is $wp_admin_bar->add_node().
func AddBarNode(id, parent, title, href, capability, screens string, priority int32) error {
	return check(admin.AddBarNode(id, parent, title, href, capability, screens, priority))
}

// Assets

const (
	Script = assets.AssetKindScript
	Style  = assets.AssetKindStyle
)

// RegisterStyle is wp_register_style().
func RegisterStyle(handle, src string, deps []string, version string) error {
	return check(assets.Register(assets.Asset{
		Kind: Style, Handle: handle, Src: src,
		Deps: cm.ToList(deps), Version: cm.Some(version), Placement: "all",
	}))
}

// RegisterScript is wp_register_script().
func RegisterScript(handle, src string, deps []string, version string, inFooter bool) error {
	placement := "false"
	if inFooter {
		placement = "true"
	}
	return check(assets.Register(assets.Asset{
		Kind: Script, Handle: handle, Src: src,
		Deps: cm.ToList(deps), Version: cm.Some(version), Placement: placement,
	}))
}

// EnqueueStyle is wp_enqueue_style().
func EnqueueStyle(handle string) error { return check(assets.Enqueue(Style, handle)) }

// EnqueueScript is wp_enqueue_script().
func EnqueueScript(handle string) error { return check(assets.Enqueue(Script, handle)) }

// Localize is wp_localize_script().
func Localize(handle, name, l10n string) error {
	_, err := answer(assets.Localize(handle, name, l10n))
	return err
}
