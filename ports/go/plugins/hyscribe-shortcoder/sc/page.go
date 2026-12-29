// SPDX-License-Identifier: AGPL-3.0-or-later

package sc

import "strings"

// PageSlug is the settings page slug.
const PageSlug = "sc-settings"

// NonceName is the nonce action for the settings form.
const NonceName = "sc_settings_nonce"

// PluginFile is the original plugin's main file path.
const PluginFile = "shortcoder/shortcoder.php"

// ActionLink returns the HTML for the plugin action link.
func ActionLink() string {
	return `<a href="edit.php?post_type=shortcoder">View shortcodes</a>`
}

// RenderSettingsPage renders the settings page HTML.
func RenderSettingsPage(s *Settings, saved, nonceField string) string {
	var b strings.Builder

	b.WriteString(`<div class="wrap">`)
	b.WriteString(`<div class="head_wrap">`)
	b.WriteString(`<h1>Shortcoder - General Settings</h1>`)
	b.WriteString(`</div>`)

	if saved != "" {
		b.WriteString(`<div class="notice notice-success is-dismissible"><p>Successfully saved the changes !</p></div>`)
	}

	b.WriteString(`<div id="main">`)
	b.WriteString(`<form method="post">`)
	b.WriteString(nonceField)
	b.WriteString(`<input type="hidden" name="sc_save" value="1" />`)

	b.WriteString(`<table class="form-table">`)

	// Default editor
	b.WriteString(`<tr><th>Default editor</th><td>`)
	b.WriteString(`<select name="sc_default_editor">`)
	for _, opt := range []struct{ val, label string }{
		{"text", "Text editor"},
		{"visual", "Visual editor"},
		{"code", "Code editor"},
	} {
		b.WriteString(`<option value="` + EscAttr(opt.val) + `"`)
		if s.DefaultEditor == opt.val {
			b.WriteString(` selected="selected"`)
		}
		b.WriteString(`>` + EscHTML(opt.label) + `</option>`)
	}
	b.WriteString(`</select>`)
	b.WriteString(`<p class="description">The default editor mode when creating new shortcodes</p>`)
	b.WriteString(`</td></tr>`)

	// Default content
	b.WriteString(`<tr><th>Default shortcode content</th><td>`)
	b.WriteString(`<textarea id="sc_default_content" name="sc_default_content" class="widefat">`)
	b.WriteString(EscHTML(s.DefaultContent))
	b.WriteString(`</textarea>`)
	b.WriteString(`<p class="description">The default shortcode content when creating new shortcodes</p>`)
	b.WriteString(`</td></tr>`)

	// Show content in list
	b.WriteString(`<tr><th>Show content in "All shortcodes" page</th><td>`)
	b.WriteString(`<select name="sc_list_content">`)
	for _, opt := range []struct{ val, label string }{
		{"no", "Hidden"},
		{"100", "100 characters"},
		{"200", "200 characters"},
	} {
		b.WriteString(`<option value="` + EscAttr(opt.val) + `"`)
		if s.ListContent == opt.val {
			b.WriteString(` selected="selected"`)
		}
		b.WriteString(`>` + EscHTML(opt.label) + `</option>`)
	}
	b.WriteString(`</select>`)
	b.WriteString(`<p class="description">List the shortcode content in "All shortcodes" page.</p>`)
	b.WriteString(`</td></tr>`)

	// Sanitize custom parameters
	b.WriteString(`<tr><th>Sanitize custom parameter value</th><td>`)
	b.WriteString(yesNoSelect("sc_sanitize_custom_parameters", s.SanitizeCustomParams))
	b.WriteString(`<p class="description">Sanitize shortcode parameter values before replacing them in shortcode content.</p>`)
	b.WriteString(`</td></tr>`)

	// Sanitize custom fields
	b.WriteString(`<tr><th>Sanitize custom field value</th><td>`)
	b.WriteString(yesNoSelect("sc_sanitize_custom_fields", s.SanitizeCustomFields))
	b.WriteString(`<p class="description">Sanitize custom field values before replacing them in shortcode content.</p>`)
	b.WriteString(`</td></tr>`)

	// Allow editor insert
	b.WriteString(`<tr><th>Allow editors to insert shortcodes</th><td>`)
	b.WriteString(yesNoSelect("sc_allow_editor_insert", s.AllowEditorInsert))
	b.WriteString(`<p class="description">Allow users with the Editor role to browse and insert existing shortcodes in the post editor.</p>`)
	b.WriteString(`</td></tr>`)

	b.WriteString(`</table>`)

	b.WriteString(`<p><button type="submit" class="button button-primary">Save settings</button></p>`)
	b.WriteString(`</form>`)
	b.WriteString(`</div>`)
	b.WriteString(`</div>`)

	return b.String()
}

func yesNoSelect(name, value string) string {
	var b strings.Builder
	b.WriteString(`<select name="` + EscAttr(name) + `">`)
	b.WriteString(`<option value="no"`)
	if value != "yes" {
		b.WriteString(` selected="selected"`)
	}
	b.WriteString(`>No</option>`)
	b.WriteString(`<option value="yes"`)
	if value == "yes" {
		b.WriteString(` selected="selected"`)
	}
	b.WriteString(`>Yes</option>`)
	b.WriteString(`</select>`)
	return b.String()
}

// SaveSettings reads POST data and returns updated settings.
func SaveSettings(post map[string]string, stored string) string {
	s := ParseSettings(stored)

	if v, ok := post["sc_default_editor"]; ok {
		s.DefaultEditor = v
	}
	if v, ok := post["sc_default_content"]; ok {
		s.DefaultContent = v
	}
	if v, ok := post["sc_list_content"]; ok {
		s.ListContent = v
	}
	if v, ok := post["sc_sanitize_custom_parameters"]; ok {
		s.SanitizeCustomParams = v
	}
	if v, ok := post["sc_sanitize_custom_fields"]; ok {
		s.SanitizeCustomFields = v
	}
	if v, ok := post["sc_allow_editor_insert"]; ok {
		s.AllowEditorInsert = v
	}

	return SettingsJSON(&s)
}
