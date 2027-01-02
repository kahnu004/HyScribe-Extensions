// SPDX-License-Identifier: AGPL-3.0-or-later

package sh

import "sort"

// DefaultSettings returns the default settings matching the PHP plugin.
func DefaultSettings() Settings {
	return Settings{
		ShowOnDashboard:    true,
		ShowInAdminBar:     true,
		MenuPageLocation:   "top",
		PagerSize:          20,
		PagerSizeDashboard: 5,
		RetentionDays:      60,
	}
}

// pageCSS returns the full CSS matching the PHP plugin's styles.css and
// variables.css for server-rendered HTML.
func pageCSS() string {
	return `<style>
:root{--sh-color-gray:#c3c4c7;--sh-color-gray-2:#a7aaad;--sh-color-gray-3:#646970;--sh-color-gray-4:#ededed;--sh-color-green:#3f9349;--sh-color-separator:rgb(229,229,229);--sh-color-item-hover:#fafafa;--sh-color-white:#fff;--sh-font-size-small:0.75rem;--sh-font-size-normal:0.8125rem;--sh-spacing-small:0.5rem;--sh-spacing-medium:1rem;--sh-spacing-large:1.5rem;--sh-border-radius:4px}

/* Page Header - white bar matching PHP sh-PageHeader */
.sh-PageHeader{margin:0 0 0 -20px;padding:var(--sh-spacing-large);background:#fff;border-bottom:1px solid var(--sh-color-gray);display:flex;flex-wrap:wrap;align-items:center;justify-content:space-between;column-gap:1rem}
.sh-PageHeader-titleGroup{display:flex;align-items:center;gap:10px;flex:1}
.sh-PageHeader-title{font-size:23px;font-weight:400;margin:0;line-height:1;padding:0}
.sh-PageHeader-titleLink{display:inline-flex;align-items:center;gap:8px;color:inherit;text-decoration:none;font-weight:600}
.sh-PageHeader-settingsNav{display:flex;align-items:center;gap:var(--sh-spacing-small)}
.sh-PageHeader-settingsIcon{display:inline-flex;align-items:center;gap:5px;color:#1d2327;font-weight:600;text-decoration:none;font-size:var(--sh-font-size-small);padding:4px;padding-left:var(--sh-spacing-medium);border-left:1px solid var(--sh-color-gray);transition:color .15s ease}
.sh-PageHeader-settingsIcon:hover{color:#2271b1}
.sh-HeaderStatus{display:flex;align-items:center;font-size:var(--sh-font-size-small)}
.sh-HeaderStatus-zone{display:flex;flex-wrap:wrap;align-items:center;list-style:none;margin:0;padding:0}
.sh-HeaderStatus-item{display:inline-flex;align-items:center;white-space:nowrap}
.sh-HeaderStatus-item-inner{display:inline-flex;align-items:center;gap:4px;text-decoration:none;color:var(--sh-color-gray-3);padding:4px 8px}
a.sh-HeaderStatus-item-inner:hover{color:#2271b1}

/* Search and Filters bar */
.sh-SearchBar{background:#fff;padding:16px 20px;border-bottom:1px solid var(--sh-color-separator);display:flex;align-items:center;gap:12px;flex-wrap:wrap;margin:0 0 0 -20px}
.sh-SearchBar input[type="search"]{padding:6px 12px;border:1px solid var(--sh-color-gray);border-radius:var(--sh-border-radius);font-size:14px;width:300px;outline:none}
.sh-SearchBar input[type="search"]:focus{border-color:#2271b1;box-shadow:0 0 0 1px #2271b1}
.sh-SearchBar select{padding:6px 12px;border:1px solid var(--sh-color-gray);border-radius:var(--sh-border-radius);font-size:14px;background:#fff;min-width:150px}
.sh-SearchBar .button{padding:6px 16px;border:1px solid #2271b1;background:#2271b1;color:#fff;border-radius:var(--sh-border-radius);font-size:14px;cursor:pointer;font-weight:500}
.sh-SearchBar .button:hover{background:#135e96}
.sh-SearchBar .button-secondary{background:#fff;color:#1d2327;border-color:var(--sh-color-gray)}
.sh-SearchBar .button-secondary:hover{border-color:#2271b1;color:#2271b1}

/* Layout: main content + sidebar */
.sh-Layout{display:flex;gap:20px;margin-top:16px}
.sh-Layout-main{flex:1;min-width:0}
.sh-Layout-sidebar{width:320px;flex-shrink:0}
@media(max-width:1200px){.sh-Layout{flex-direction:column}.sh-Layout-sidebar{width:100%}}

/* Toolbar */
.sh-Toolbar{display:flex;align-items:center;justify-content:space-between;padding:10px 16px;background:#f6f7f7;border:1px solid var(--sh-color-separator);border-radius:var(--sh-border-radius) var(--sh-border-radius) 0 0;border-bottom:none}
.sh-Toolbar-left{display:flex;align-items:center;gap:16px}
.sh-Toolbar-right{display:flex;align-items:center;gap:8px}
.sh-Toolbar-count{font-weight:600;color:#1d2327;font-size:var(--sh-font-size-normal)}
.sh-Toolbar-action{display:inline-flex;align-items:center;gap:4px;color:var(--sh-color-gray-3);text-decoration:none;font-size:var(--sh-font-size-small);padding:4px 8px;border-radius:var(--sh-border-radius)}
.sh-Toolbar-action:hover{color:#2271b1;background:rgba(0,0,0,.04)}
.sh-ViewToggle{display:inline-flex;border:1px solid var(--sh-color-gray);border-radius:var(--sh-border-radius);overflow:hidden}
.sh-ViewToggle button{background:#fff;border:none;padding:4px 8px;cursor:pointer;color:var(--sh-color-gray-3);font-size:16px;line-height:1;border-right:1px solid var(--sh-color-gray)}
.sh-ViewToggle button:last-child{border-right:none}
.sh-ViewToggle button.active{background:#f0f0f1;color:#1d2327}
.sh-ClearBtn{background:#d63638;color:#fff;border:1px solid #d63638;padding:4px 12px;border-radius:var(--sh-border-radius);cursor:pointer;font-size:13px;text-decoration:none}
.sh-ClearBtn:hover{background:#b32d2e;border-color:#b32d2e;color:#fff}

/* Event list */
.sh-EventList{border:1px solid var(--sh-color-separator);border-radius:0 0 var(--sh-border-radius) var(--sh-border-radius);background:#fff;list-style:none;margin:0;padding:0}
.sh-DateSep{padding:8px 16px;background:#f6f7f7;color:var(--sh-color-gray-3);font-size:var(--sh-font-size-small);font-weight:600;border-bottom:1px solid var(--sh-color-separator);text-align:center}
.sh-Event{display:flex;gap:12px;padding:16px;border-bottom:1px solid var(--sh-color-separator);transition:background .15s}
.sh-Event:last-child{border-bottom:none}
.sh-Event:hover{background:var(--sh-color-item-hover)}
.sh-Event-avatar{width:36px;height:36px;min-width:36px;border-radius:50%;background:var(--sh-color-gray-4);display:flex;align-items:center;justify-content:center;font-size:14px;font-weight:600;color:var(--sh-color-gray-3);overflow:hidden;margin-top:2px}
.sh-Event-body{flex:1;min-width:0}
.sh-Event-header{font-size:var(--sh-font-size-small);color:var(--sh-color-gray-3);line-height:1.4;margin-bottom:4px}
.sh-Event-header a{color:#2271b1;text-decoration:none;font-weight:500}
.sh-Event-header a:hover{text-decoration:underline}
.sh-Event-message{font-size:15px;color:#1d2327;word-break:break-word}
.sh-Level{display:inline-block;padding:1px 6px;border-radius:3px;font-size:11px;font-weight:500;text-transform:uppercase;margin-left:6px;vertical-align:middle}
.sh-Level--info{background:#e7f5fe;color:#0a4b78}
.sh-Level--warning{background:#fcf0e3;color:#6e3b00}
.sh-Level--error,.sh-Level--critical,.sh-Level--alert,.sh-Level--emergency{background:#fce4e4;color:#8a1116}
.sh-Level--debug{background:#f0f0f1;color:#50575e}
.sh-Level--notice{background:#e7f5fe;color:#0a4b78}
.sh-EmptyState{padding:60px 16px;text-align:center;color:var(--sh-color-gray-3);font-size:15px}

/* Pagination */
.sh-Pagination{display:flex;align-items:center;gap:8px;padding:12px 16px;border-top:1px solid var(--sh-color-separator);background:#f6f7f7;justify-content:center;border:1px solid var(--sh-color-separator);border-top:none;border-radius:0 0 var(--sh-border-radius) var(--sh-border-radius)}
.sh-Pagination a{text-decoration:none;padding:4px 12px;border:1px solid var(--sh-color-gray);border-radius:3px;color:#2271b1;background:#fff;font-size:13px}
.sh-Pagination a:hover{border-color:#2271b1}
.sh-Pagination .current{font-weight:600;color:#1d2327;font-size:13px}

/* Sidebar cards */
.sh-SidebarCard{background:#fff;border:1px solid var(--sh-color-separator);border-radius:8px;padding:20px;margin-bottom:16px}
.sh-SidebarCard h3{margin:0 0 16px;font-size:16px;font-weight:600}
.sh-Stats{display:flex;text-align:center;gap:0;margin-bottom:16px}
.sh-Stats a{flex:1;text-decoration:none;color:inherit;padding:8px 4px;border-radius:var(--sh-border-radius)}
.sh-Stats a:hover{background:#f6f7f7}
.sh-Stats-label{display:block;font-size:12px;color:var(--sh-color-gray-3)}
.sh-Stats-num{display:block;font-size:24px;font-weight:600;color:#2271b1}
.sh-Stats-sublabel{display:block;font-size:11px;color:var(--sh-color-gray-3)}
.sh-SidebarCard .sh-info{font-size:13px;color:var(--sh-color-gray-3);margin:8px 0}
.sh-SidebarCard .sh-info strong{color:#1d2327}

/* Settings */
.sh-SettingsTabs{border-bottom:1px solid rgb(206,206,206);margin-left:-20px;padding-left:20px}
.sh-SettingsTabs-tabs{display:flex;list-style:none;margin:0;padding:0}
.sh-SettingsTabs-link{text-decoration:none;display:block;padding:1rem 1.5rem;color:inherit}
.sh-SettingsTabs-link.is-active{font-weight:bold;box-shadow:inset 0 -2px #979797}
a.sh-SettingsTabs-link:hover{color:var(--sh-color-green)}
.sh-SettingsCard{background:var(--sh-color-white);border-radius:8px;padding:var(--sh-spacing-large);border:1px solid var(--sh-color-separator);margin-bottom:var(--sh-spacing-medium)}
.sh-SettingsCard h2{margin-top:0;margin-bottom:var(--sh-spacing-small);display:flex;align-items:center;gap:8px;font-size:1.1em}
.sh-SettingsCard .form-table{border-collapse:collapse;width:100%}
.sh-SettingsCard .form-table th{width:220px;padding:var(--sh-spacing-medium) 0;vertical-align:top;text-align:left;font-weight:600;color:#1d2327}
.sh-SettingsCard .form-table td{padding:var(--sh-spacing-medium) 10px}
.sh-SettingsCard .form-table td label{display:block;margin-bottom:4px;cursor:pointer}
.sh-SettingsCard .form-table td p{margin:0 0 6px}
.sh-SettingsCard .form-table tr{border-bottom:1px solid var(--sh-color-separator)}
.sh-SettingsCard .form-table tr:last-child{border-bottom:none}
</style>`
}

func shLogoSVG() string {
	return `<svg xmlns="http://www.w3.org/2000/svg" width="28" height="28" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><circle cx="12" cy="12" r="10"/><polyline points="12 6 12 12 16 14"/></svg>`
}

// LogPage renders the event log page matching the PHP plugin's full layout.
func LogPage(entries []LogEntry, total, page, perPage int, clearNonce, settingsURL string, retDays int, menuSlug string) string {
	html := pageCSS()

	// Header bar
	html += `<header class="sh-PageHeader">`
	html += `<div class="sh-PageHeader-titleGroup">`
	html += `<h1 class="sh-PageHeader-title"><a href="admin?page=` + EscAttr(menuSlug) + `" class="sh-PageHeader-titleLink">` + shLogoSVG() + ` Simple History</a></h1>`
	html += `<nav class="sh-PageHeader-settingsNav">`
	html += `<a href="` + EscAttr(settingsURL) + `" class="sh-PageHeader-settingsIcon"><span class="dashicons dashicons-admin-generic"></span> Settings</a>`
	html += `<div class="sh-HeaderStatus"><ul class="sh-HeaderStatus-zone">`
	html += `<li class="sh-HeaderStatus-item"><a href="` + EscAttr(settingsURL) + `" class="sh-HeaderStatus-item-inner"><span class="dashicons dashicons-clock"></span> History kept: ` + itoa(retDays) + ` days</a></li>`
	html += `</ul></div>`
	html += `</nav></div></header>`

	// Search bar
	html += `<div class="sh-SearchBar">`
	html += `<span class="dashicons dashicons-search" style="color:var(--sh-color-gray-2);font-size:20px;line-height:32px;"></span>`
	html += `<input type="search" placeholder="Search events" style="flex:1;max-width:400px;">`
	html += `<select><option selected>Last 30 days</option><option>Today</option><option>Yesterday</option><option>Last 7 days</option><option>Last 14 days</option><option>Last 60 days</option><option>All dates</option></select>`
	html += `<button class="button" type="button">Search events</button>`
	html += `<button class="button button-secondary" type="button"><span class="dashicons dashicons-filter" style="font-size:16px;width:16px;height:16px;line-height:16px;vertical-align:middle;"></span> Filters</button>`
	html += `</div>`

	// Layout: main + sidebar
	html += `<div class="sh-Layout"><div class="sh-Layout-main">`

	// Toolbar
	html += `<div class="sh-Toolbar">`
	html += `<div class="sh-Toolbar-left"><span class="sh-Toolbar-count">` + itoa(total) + ` events</span></div>`
	html += `<div class="sh-Toolbar-right">`
	html += `<div class="sh-ViewToggle">`
	html += `<button class="active" title="Detailed view"><span class="dashicons dashicons-editor-alignleft"></span></button>`
	html += `<button title="Compact view"><span class="dashicons dashicons-list-view"></span></button>`
	html += `</div>`
	html += `<form method="post" style="margin:0;display:inline;">`
	html += `<input type="hidden" name="action" value="simple_history_clear_log">`
	html += `<input type="hidden" name="_wpnonce" value="` + EscAttr(clearNonce) + `">`
	html += `<button type="submit" class="sh-ClearBtn" onclick="return confirm('Are you sure you want to clear the log? This cannot be undone.');">Clear log now</button>`
	html += `</form>`
	html += `</div></div>`

	// Event list
	html += `<ul class="sh-EventList">`

	if len(entries) == 0 {
		html += `<li class="sh-EmptyState">No events found. When you or other users make changes, they will appear here.</li>`
	}

	lastDate := ""
	for _, e := range entries {
		date := e.Date
		if len(date) >= 10 {
			day := date[:10]
			if day != lastDate {
				html += `<li class="sh-DateSep">` + EscHTML(day) + `</li>`
				lastDate = day
			}
		}

		msgKey := ""
		for _, c := range e.Contexts {
			if c.Key == "_message_key" {
				msgKey = c.Value
				break
			}
		}
		message := e.Message
		if msgKey != "" {
			tmpl := MessageForKey(e.Logger, msgKey)
			message = FormatMessage(tmpl, e.Contexts)
		}

		userName := initiatorName(e.Initiator)
		userDisplay := userName
		if e.UserLogin != "" {
			userDisplay = EscHTML(e.UserLogin)
			if e.UserEmail != "" {
				userDisplay += ` (` + EscHTML(e.UserEmail) + `)`
			}
		}

		loggerLabel := loggerName(e.Logger)

		html += `<li class="sh-Event">`
		html += `<div class="sh-Event-avatar">` + avatarLetter(userName) + `</div>`
		html += `<div class="sh-Event-body">`
		html += `<div class="sh-Event-header">`
		html += `<a href="#">` + userDisplay + `</a>`
		html += ` <span>` + EscHTML(e.Date) + `</span>`
		html += ` &middot; <span>Using ` + EscHTML(loggerLabel) + `</span>`
		html += `</div>`
		html += `<div class="sh-Event-message">` + message
		html += ` <span class="sh-Level sh-Level--` + EscAttr(e.Level) + `">` + EscHTML(e.Level) + `</span>`
		html += `</div>`
		html += `</div></li>`
	}

	html += `</ul>`

	// Pagination
	totalPages := total / perPage
	if total%perPage != 0 {
		totalPages++
	}
	if totalPages > 1 {
		html += `<div class="sh-Pagination">`
		if page > 1 {
			html += `<a href="?page=` + EscAttr(menuSlug) + `&paged=` + itoa(page-1) + `">&laquo; Previous</a>`
		}
		html += `<span class="current">Page ` + itoa(page) + ` of ` + itoa(totalPages) + `</span>`
		if page < totalPages {
			html += `<a href="?page=` + EscAttr(menuSlug) + `&paged=` + itoa(page+1) + `">Next &raquo;</a>`
		}
		html += `</div>`
	}

	html += `</div>` // end main

	// Sidebar
	html += `<div class="sh-Layout-sidebar">`

	// History Insights card
	html += `<div class="sh-SidebarCard">`
	html += `<h3>History Insights</h3>`
	html += `<div class="sh-Stats">`
	html += `<a href="?page=` + EscAttr(menuSlug) + `&date=lastdays:1">`
	html += `<span class="sh-Stats-label">Today</span><span class="sh-Stats-num">` + itoa(total) + `</span><span class="sh-Stats-sublabel">events</span></a>`
	html += `<a href="?page=` + EscAttr(menuSlug) + `&date=lastdays:7">`
	html += `<span class="sh-Stats-label">7 days</span><span class="sh-Stats-num">` + itoa(total) + `</span><span class="sh-Stats-sublabel">events</span></a>`
	html += `<a href="?page=` + EscAttr(menuSlug) + `&date=lastdays:30">`
	html += `<span class="sh-Stats-label">30 days</span><span class="sh-Stats-num">` + itoa(total) + `</span><span class="sh-Stats-sublabel">events</span></a>`
	html += `</div>`
	html += `<p class="sh-info"><strong>` + itoa(total) + ` events</strong> in database. Events auto-removed after <a href="` + EscAttr(settingsURL) + `">` + itoa(retDays) + ` days</a>.</p>`
	html += `</div>`

	html += `</div>` // end sidebar
	html += `</div>` // end layout

	return html
}

// SettingsPage renders the settings page matching the PHP plugin's General tab.
func SettingsPage(settingsFields string, s Settings, menuSlug string) string {
	html := pageCSS()

	// Header
	html += `<header class="sh-PageHeader">`
	html += `<div class="sh-PageHeader-titleGroup">`
	html += `<h1 class="sh-PageHeader-title"><a href="admin?page=` + EscAttr(menuSlug) + `" class="sh-PageHeader-titleLink">` + shLogoSVG() + ` Simple History</a></h1>`
	html += `<nav class="sh-PageHeader-settingsNav">`
	html += `<a href="admin?page=` + EscAttr(menuSlug) + `" class="sh-PageHeader-settingsIcon"><span class="dashicons dashicons-list-view"></span> Event Log</a>`
	html += `<div class="sh-HeaderStatus"><ul class="sh-HeaderStatus-zone">`
	html += `<li class="sh-HeaderStatus-item"><span class="sh-HeaderStatus-item-inner"><span class="dashicons dashicons-clock"></span> History kept: ` + itoa(s.RetentionDays) + ` days</span></li>`
	html += `</ul></div>`
	html += `</nav></div></header>`

	// Tabs
	html += `<nav class="sh-SettingsTabs"><ul class="sh-SettingsTabs-tabs">`
	html += `<li><a href="#" class="sh-SettingsTabs-link is-active">General</a></li>`
	html += `</ul></nav>`

	// Form
	html += `<div class="wrap" style="margin-top:20px;"><form method="post" action="options.php">`
	html += settingsFields

	html += `<div class="sh-SettingsCard">`
	html += `<h2><span class="dashicons dashicons-admin-generic"></span> General</h2>`
	html += `<table class="form-table"><tbody>`

	html += `<tr><th scope="row">Show history</th><td>`
	html += `<label><input type="checkbox" name="simple_history_show_on_dashboard" value="1"` + checked(s.ShowOnDashboard) + `> on the dashboard</label>`
	html += `<label><input type="checkbox" name="simple_history_show_in_admin_bar" value="1"` + checked(s.ShowInAdminBar) + `> in the admin bar</label>`
	html += `</td></tr>`

	html += `<tr><th scope="row">History menu position</th><td><fieldset>`
	html += `<label><input type="radio" name="simple_history_menu_page_location" value="top"` + radio(s.MenuPageLocation, "top") + `> Top of main menu</label>`
	html += `<label><input type="radio" name="simple_history_menu_page_location" value="bottom"` + radio(s.MenuPageLocation, "bottom") + `> Bottom of main menu</label>`
	html += `<label><input type="radio" name="simple_history_menu_page_location" value="inside_dashboard"` + radio(s.MenuPageLocation, "inside_dashboard") + `> Inside dashboard menu item</label>`
	html += `<label><input type="radio" name="simple_history_menu_page_location" value="inside_tools"` + radio(s.MenuPageLocation, "inside_tools") + `> Inside tools menu item</label>`
	html += `</fieldset></td></tr>`

	html += `<tr><th scope="row">Items per page</th><td>`
	html += `<p>Number of items per page on the log page</p><select name="simple_history_pager_size">`
	for _, v := range []int{5, 10, 15, 20, 25, 30, 40, 50, 75, 100} {
		html += `<option value="` + itoa(v) + `"` + selected(s.PagerSize, v) + `>` + itoa(v) + `</option>`
	}
	html += `</select><br><br><p>Number of items per page on the dashboard</p><select name="simple_history_pager_size_dashboard">`
	for _, v := range []int{5, 10, 15, 20, 25, 30, 40, 50, 75, 100} {
		html += `<option value="` + itoa(v) + `"` + selected(s.PagerSizeDashboard, v) + `>` + itoa(v) + `</option>`
	}
	html += `</select></td></tr>`

	html += `<tr><th scope="row">Clear log</th><td>`
	html += `<p>Activity older than ` + itoa(s.RetentionDays) + ` days is automatically cleaned up to keep your database lean.</p>`
	html += `</td></tr>`

	html += `</tbody></table></div>`
	html += `<p class="submit"><input type="submit" name="submit" id="submit" class="button button-primary" value="Save Changes"></p>`
	html += `</form></div>`
	return html
}

// DashboardWidget renders the dashboard widget HTML.
func DashboardWidget(entries []LogEntry) string {
	if len(entries) == 0 {
		return `<p>No events logged yet.</p>`
	}
	var html string
	for _, e := range entries {
		msgKey := ""
		for _, c := range e.Contexts {
			if c.Key == "_message_key" {
				msgKey = c.Value
				break
			}
		}
		message := e.Message
		if msgKey != "" {
			tmpl := MessageForKey(e.Logger, msgKey)
			message = FormatMessage(tmpl, e.Contexts)
		}
		initiator := ""
		if e.UserLogin != "" {
			initiator = `<strong>` + EscHTML(e.UserLogin) + `</strong>: `
		}
		html += `<div style="padding:8px 0;border-bottom:1px solid #f0f0f1;">`
		html += `<span style="color:#787c82;font-size:12px;">` + EscHTML(e.Date) + `</span><br>`
		html += initiator + message
		html += `</div>`
	}
	return html
}

// EventToJSON converts a LogEntry to a JSON string for the REST API.
func EventToJSON(e LogEntry) string {
	var b []byte
	b = append(b, '{')
	b = append(b, `"id":`...)
	b = append(b, e.ID...)
	b = append(b, `,"date":`...)
	b = append(b, JSONString(e.Date)...)
	b = append(b, `,"logger":`...)
	b = append(b, JSONString(e.Logger)...)
	b = append(b, `,"level":`...)
	b = append(b, JSONString(e.Level)...)
	b = append(b, `,"message":`...)
	msgKey := ""
	for _, c := range e.Contexts {
		if c.Key == "_message_key" {
			msgKey = c.Value
			break
		}
	}
	message := e.Message
	if msgKey != "" {
		tmpl := MessageForKey(e.Logger, msgKey)
		message = FormatMessage(tmpl, e.Contexts)
	}
	b = append(b, JSONString(message)...)
	b = append(b, `,"initiator":`...)
	b = append(b, JSONString(e.Initiator)...)
	b = append(b, `,"occasions":`...)
	b = append(b, itoa(e.Occasions)...)
	b = append(b, `,"context":{`...)
	keys := make([]string, 0, len(e.Contexts))
	ctx := make(map[string]string, len(e.Contexts))
	for _, c := range e.Contexts {
		if c.Key != "_message_key" {
			keys = append(keys, c.Key)
			ctx[c.Key] = c.Value
		}
	}
	sort.Strings(keys)
	for i, k := range keys {
		if i > 0 {
			b = append(b, ',')
		}
		b = append(b, JSONString(k)...)
		b = append(b, ':')
		b = append(b, JSONString(ctx[k])...)
	}
	b = append(b, '}', '}')
	return string(b)
}

// EventsToJSON converts a slice of LogEntry to a JSON response.
func EventsToJSON(entries []LogEntry, total, totalPages, page int) string {
	var b []byte
	b = append(b, `{"events":[`...)
	for i, e := range entries {
		if i > 0 {
			b = append(b, ',')
		}
		b = append(b, EventToJSON(e)...)
	}
	b = append(b, `],"total":`...)
	b = append(b, itoa(total)...)
	b = append(b, `,"total_pages":`...)
	b = append(b, itoa(totalPages)...)
	b = append(b, `,"page":`...)
	b = append(b, itoa(page)...)
	b = append(b, '}')
	return string(b)
}

// SettingsLink returns the HTML for the plugin action link.
func SettingsLink(url string) string {
	return `<a href="` + EscAttr(url) + `">View history</a>`
}

func initiatorName(initiator string) string {
	switch initiator {
	case InitiatorUser:
		return "User"
	case InitiatorCron:
		return "Cron"
	case InitiatorPlugin:
		return "WordPress"
	case InitiatorWebUser:
		return "Visitor"
	case InitiatorOther:
		return "Other"
	}
	return EscHTML(initiator)
}

func loggerName(logger string) string {
	switch logger {
	case LoggerPost:
		return "Posts"
	case LoggerUser:
		return "Users"
	case LoggerPlugin:
		return "Plugins"
	case LoggerOptions:
		return "Settings"
	case LoggerComment:
		return "Comments"
	case LoggerTerm:
		return "Categories"
	case LoggerMedia:
		return "Media"
	case LoggerSelf:
		return "Simple History"
	}
	return logger
}

func checked(v bool) string {
	if v {
		return ` checked="checked"`
	}
	return ""
}

func radio(current, value string) string {
	if current == value {
		return ` checked="checked"`
	}
	return ""
}

func selected(current, value int) string {
	if current == value {
		return ` selected="selected"`
	}
	return ""
}

func avatarLetter(name string) string {
	if len(name) == 0 {
		return "?"
	}
	for i := 0; i < len(name); i++ {
		c := name[i]
		if c >= 'A' && c <= 'Z' {
			return string([]byte{c})
		}
		if c >= 'a' && c <= 'z' {
			return string([]byte{c - 32})
		}
	}
	return string([]byte{name[0]})
}
