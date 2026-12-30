// SPDX-License-Identifier: AGPL-3.0-or-later

// HyScribe Shortcoder: Shortcoder 6.7's [sc] shortcode that replaces
// named snippets with custom parameters, WordPress variables and custom
// fields, its custom post type and taxonomy, and its settings page. The
// plugin's own logic is in package sc; this file wires it to the host.
//
// SDK 0.9 wires: the shortcoder custom post type and sc_tag taxonomy,
// the [sc] shortcode, the settings page under Shortcoder > Settings,
// the plugin_action_links filter, and the settings load- action.
package main

import (
	"strings"

	"hyscribe-shortcoder/hs"
	"hyscribe-shortcoder/sc"
)

const (
	optionName = "sc_settings"
	pageHook   = "settings_page_" + sc.PageSlug
)

const (
	cbShortcode uint32 = iota
	cbActionLink
	cbPage
	cbLoad
)

func main() {}

func init() {
	hs.Export(hs.Plugin{
		Init:     register,
		Activate: activate,
		Callbacks: []hs.Callback{
			cbShortcode:  shortcode,
			cbActionLink: actionLink,
			cbPage:       page,
			cbLoad:       load,
		},
	})
}

func register() error {
	steps := []func() error{
		func() error {
			return hs.RegisterPostType(sc.PostType, `{`+
				`"label":"Shortcode",`+
				`"supports":false,`+
				`"hierarchical":false,`+
				`"public":false,`+
				`"show_ui":true,`+
				`"show_in_menu":true,`+
				`"menu_position":25,`+
				`"show_in_admin_bar":true,`+
				`"show_in_nav_menus":true,`+
				`"can_export":true,`+
				`"has_archive":false,`+
				`"exclude_from_search":true,`+
				`"publicly_queryable":false,`+
				`"show_in_rest":false,`+
				`"map_meta_cap":true,`+
				`"capability_type":"shortcoder"`+
				`}`)
		},
		// sc_tag taxonomy: not registered here because the manifest does not
		// support declaring custom taxonomies yet. Existing sc_tag terms on
		// shortcoder posts from the original plugin are preserved.
		func() error { return hs.AddShortcode("sc", cbShortcode) },
		func() error {
			return hs.AddFilter("plugin_action_links_"+sc.PluginFile, cbActionLink, 10, 1)
		},
		func() error {
			return hs.AddMenuPage("options-general.php",
				"Shortcoder - Settings", "Shortcoder",
				"manage_options", sc.PageSlug, cbPage)
		},
		func() error { return hs.AddAction("load-"+pageHook, cbLoad, 10, 0) },
	}
	for _, step := range steps {
		if err := step(); err != nil {
			return err
		}
	}
	return nil
}

func activate() error {
	// Ensure the version option is set for future upgrades
	if _, ok, _ := hs.GetOption("shortcoder_version"); !ok {
		_ = hs.AddOption("shortcoder_version", hs.Text("6.7"))
	}
	return nil
}

func fromHost(v hs.Value) string {
	switch v.F0 {
	case hs.KindText:
		return v.F3
	case hs.KindJSON:
		return v.F3
	case hs.KindInt:
		return sc.Itoa64(v.F1)
	case hs.KindBool:
		if v.F1 != 0 {
			return "1"
		}
		return ""
	case hs.KindFloat:
		return sc.Itoa64(int64(v.F2))
	}
	return ""
}

func hostText(name string, args ...hs.Value) string {
	v, err := hs.Get(name, args...)
	if err != nil {
		return ""
	}
	return fromHost(v)
}

func getSettings() sc.Settings {
	v, ok, _ := hs.GetOption(optionName)
	if !ok {
		return sc.DefaultSettings()
	}
	return sc.ParseSettings(fromHost(v))
}

// shortcode handles [sc name="..." param1="val1"][enclosed][/sc].
func shortcode(args []hs.Value) (hs.Value, error) {
	attsJSON := ""
	if len(args) > 0 {
		attsJSON = fromHost(args[0])
	}
	enclosedContent := ""
	if len(args) > 1 {
		enclosedContent = fromHost(args[1])
	}

	// Parse attributes
	atts := sc.ParsePostData(attsJSON)
	if atts == nil {
		atts = make(map[string]string)
	}

	// Get all shortcoder posts
	shortcodes := getAllShortcodes()
	if len(shortcodes) == 0 {
		return hs.Text("<!-- No shortcodes are defined -->"), nil
	}

	// Find the shortcode
	found, errMsg := sc.FindShortcode(atts, shortcodes)
	if found == nil {
		return hs.Text(errMsg), nil
	}

	// Check display conditions. Use IsErr so a host failure shows content
	// rather than silently hiding a mobile_only or desktop_only shortcode.
	isMobile, mobileErr := hs.IsErr("wp_is_mobile")
	if mobileErr != nil {
		isMobile = false
	}
	isAdmin := hs.Can("manage_options")

	if !sc.CanDisplay(&found.Settings, isMobile, isAdmin) {
		return hs.Text("<!-- Shortcode [" + sc.EscHTML(found.Name) + "] does not match the conditions -->"), nil
	}

	content := found.Content
	settings := getSettings()

	// Replace custom parameters (%%param:default%%)
	sanitizeParams := settings.SanitizeCustomParams == "yes"
	kses := func(s string) string {
		v, err := hs.Get("wp_kses_post", hs.Text(s))
		if err != nil {
			return s // keep original on host failure, never drop content
		}
		return fromHost(v)
	}
	content = sc.ReplaceCustomParams(content, atts, sanitizeParams, kses)

	// Replace WordPress parameters ($$url$$, $$title$$, etc.)
	metadata := getMetadata()
	content = sc.ReplaceWPParams(content, metadata, enclosedContent)

	// Replace custom fields ($$custom_field:name:default$$)
	sanitizeFields := settings.SanitizeCustomFields == "yes"
	getMeta := func(key string) string {
		postID := hostInt("get_the_ID")
		if postID == 0 {
			return ""
		}
		vals := hs.PostMeta(uint64(postID), key)
		if len(vals) > 0 {
			return fromHost(vals[0])
		}
		return ""
	}
	content = sc.ReplaceCustomFields(content, getMeta, sanitizeFields, kses)

	// Process content: execute nested shortcodes via do_shortcode.
	// Keep the original if the host refuses the call.
	if processed, err := hs.Get("do_shortcode", hs.Text(content)); err == nil {
		content = fromHost(processed)
	}

	return hs.Text(content), nil
}

func hostInt(name string, args ...hs.Value) int64 {
	v, err := hs.Get(name, args...)
	if err != nil {
		return 0
	}
	if v.F0 == hs.KindInt {
		return v.F1
	}
	return 0
}

// getAllShortcodes fetches all published shortcoder posts from the host.
func getAllShortcodes() map[string]*sc.Shortcode {
	found, err := hs.Posts(`{"post_type":"shortcoder","posts_per_page":-1,"post_status":"publish"}`)
	if err != nil {
		return nil
	}

	shortcodes := make(map[string]*sc.Shortcode)
	for _, p := range found.Posts.Slice() {
		settings := getSCSettings(p.ID)
		shortcodes[p.Name] = &sc.Shortcode{
			ID:       int64(p.ID),
			Name:     p.Name,
			Content:  p.Content,
			Settings: settings,
		}
	}
	return shortcodes
}

// getSCSettings reads the per-shortcode settings from post meta.
func getSCSettings(postID uint64) sc.SCSettings {
	s := sc.DefaultSCSettings()

	metaKeys := []struct {
		key  string
		dest *string
	}{
		{"_sc_description", &s.Description},
		{"_sc_disable_sc", &s.DisableSC},
		{"_sc_disable_admin", &s.DisableAdmin},
		{"_sc_editor", &s.Editor},
		{"_sc_allowed_devices", &s.AllowedDevices},
		{"_sc_execute_blocks", &s.ExecuteBlocks},
	}

	for _, mk := range metaKeys {
		vals := hs.PostMeta(postID, mk.key)
		if len(vals) > 0 {
			v := fromHost(vals[0])
			if v != "" {
				*mk.dest = v
			}
		}
	}

	// Title from the post
	if p, ok := hs.GetPost(postID); ok {
		s.Title = p.Title
	}

	return s
}

// getMetadata returns the WordPress parameter values for the current context.
func getMetadata() map[string]string {
	m := map[string]string{
		"site_name":            hostText("get_bloginfo", hs.Text("name")),
		"site_description":     hostText("get_bloginfo", hs.Text("description")),
		"site_url":             hostText("get_bloginfo", hs.Text("url")),
		"site_wpurl":           hostText("get_bloginfo", hs.Text("wpurl")),
		"site_charset":         hostText("get_bloginfo", hs.Text("charset")),
		"wp_version":           hostText("get_bloginfo", hs.Text("version")),
		"stylesheet_url":       hostText("get_bloginfo", hs.Text("stylesheet_url")),
		"stylesheet_directory": hostText("get_bloginfo", hs.Text("stylesheet_directory")),
		"atom_url":             hostText("get_bloginfo", hs.Text("atom_url")),
		"rss_url":              hostText("get_bloginfo", hs.Text("rss2_url")),
	}

	// Date parameters
	m["day"] = hostText("date_i18n", hs.Text("j"))
	m["day_lz"] = hostText("date_i18n", hs.Text("d"))
	m["day_ws"] = hostText("date_i18n", hs.Text("D"))
	m["day_wf"] = hostText("date_i18n", hs.Text("l"))
	m["month"] = hostText("date_i18n", hs.Text("n"))
	m["month_lz"] = hostText("date_i18n", hs.Text("m"))
	m["month_ws"] = hostText("date_i18n", hs.Text("M"))
	m["month_wf"] = hostText("date_i18n", hs.Text("F"))
	m["year"] = hostText("date_i18n", hs.Text("Y"))
	m["year_2d"] = hostText("date_i18n", hs.Text("y"))

	// Post-specific parameters
	postID := hostInt("get_the_ID")
	if postID > 0 {
		m["post_id"] = sc.Itoa64(postID)
		m["title"] = hostText("get_post_field", hs.Text("post_title"), hs.Int(postID))
		m["url"] = hostText("get_permalink", hs.Int(postID))
		m["short_url"] = hostText("wp_get_shortlink", hs.Int(postID))
		if m["short_url"] == "" {
			m["short_url"] = m["url"]
		}
		m["post_slug"] = hostText("get_post_field", hs.Text("post_name"), hs.Int(postID))
		m["post_excerpt"] = hostText("get_post_field", hs.Text("post_excerpt"), hs.Int(postID))
		m["post_author"] = hostText("get_the_author")
		m["post_date"] = hostText("get_the_date")
		m["post_modified_date"] = hostText("get_the_modified_date")
		m["post_comments_count"] = hostText("get_comments_number", hs.Int(postID))
		m["post_image"] = hostText("get_the_post_thumbnail_url", hs.Int(postID))
	}

	return m
}

// actionLink handles plugin_action_links filter.
func actionLink(args []hs.Value) (hs.Value, error) {
	raw := ""
	if len(args) > 0 {
		raw = fromHost(args[0])
	}
	link := jsonEsc(sc.ActionLink())
	raw = strings.TrimSpace(raw)
	if raw == "" || raw == "{}" {
		return hs.JSON(`{"view":"` + link + `"}`), nil
	}
	// Prepend: the original uses array_unshift, so View comes first.
	if len(raw) > 1 && raw[len(raw)-1] == '}' {
		return hs.JSON(`{"view":"` + link + `",` + raw[1:]), nil
	}
	if len(raw) > 1 && raw[len(raw)-1] == ']' {
		return hs.JSON(`["` + link + `",` + raw[1:]), nil
	}
	return hs.JSON(`{"view":"` + link + `"}`), nil
}

var saved string

func load([]hs.Value) (hs.Value, error) {
	if !hs.Can("manage_options") {
		return hs.Null(), nil
	}
	raw := hs.PostJSON()
	if raw == "" || raw == "{}" {
		return hs.Null(), nil
	}
	post := sc.ParsePostData(raw)
	if post == nil || post["sc_save"] != "1" {
		return hs.Null(), nil
	}
	if ok, _ := hs.Get("check_admin_referer", hs.Text(sc.NonceName), hs.Text("_wpnonce")); fromHost(ok) == "" {
		return hs.Null(), hs.WPDie("The link you followed has expired.", "Something went wrong.", 403)
	}

	storedJSON := ""
	if v, ok, _ := hs.GetOption(optionName); ok {
		storedJSON = fromHost(v)
	}
	newJSON := sc.SaveSettings(post, storedJSON)
	if err := hs.UpdateOption(optionName, hs.JSON(newJSON)); err != nil {
		return hs.Null(), err
	}
	saved = "saved"
	return hs.Null(), nil
}

func page([]hs.Value) (hs.Value, error) {
	s := getSettings()
	nonceField := hs.NonceField(sc.NonceName)
	html := sc.RenderSettingsPage(&s, saved, nonceField)
	saved = ""
	return hs.Text(html), nil
}

func jsonEsc(s string) string {
	var out []byte
	for i := 0; i < len(s); i++ {
		switch s[i] {
		case '"':
			out = append(out, '\\', '"')
		case '\\':
			out = append(out, '\\', '\\')
		case '\n':
			out = append(out, '\\', 'n')
		case '\r':
			out = append(out, '\\', 'r')
		case '\t':
			out = append(out, '\\', 't')
		default:
			if s[i] < 0x20 {
				out = append(out, '\\', 'u', '0', '0',
					"0123456789abcdef"[s[i]>>4],
					"0123456789abcdef"[s[i]&0xf])
			} else {
				out = append(out, s[i])
			}
		}
	}
	return string(out)
}
