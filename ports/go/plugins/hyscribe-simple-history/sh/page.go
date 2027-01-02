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

// pageCSS returns the inline CSS for the admin pages, matching the PHP
// plugin's style as closely as possible with server-rendered HTML.
func pageCSS() string {
	return `<style>
.sh-header{background:#1d2327;color:#fff;padding:12px 20px;display:flex;align-items:center;gap:20px;margin:-1px -1px 0 -20px;flex-wrap:wrap}
.sh-header h1{font-size:20px;font-weight:600;margin:0;color:#fff;display:flex;align-items:center;gap:8px}
.sh-header a{color:#c3c4c7;text-decoration:none;font-size:13px}
.sh-header a:hover{color:#fff}
.sh-header .sh-header-links{display:flex;gap:16px;align-items:center}
.sh-tabs{border-bottom:1px solid #c3c4c7;margin:0 0 20px;padding:9px 0 0;display:flex;gap:0}
.sh-tabs a{display:inline-block;padding:6px 12px;text-decoration:none;color:#50575e;border:1px solid transparent;border-bottom:none;margin-bottom:-1px;font-size:14px}
.sh-tabs a.active{background:#fff;border-color:#c3c4c7;border-bottom-color:#fff;color:#1d2327;font-weight:600}
.sh-tabs a:hover{color:#1d2327}
.sh-settings-section{margin:0 0 30px}
.sh-settings-section h2{font-size:16px;border-bottom:1px solid #eee;padding-bottom:8px;display:flex;align-items:center;gap:8px}
.sh-field{display:flex;padding:12px 0;border-bottom:1px solid #f0f0f1}
.sh-field-label{width:200px;min-width:200px;font-weight:600;padding-top:4px;color:#1d2327}
.sh-field-input{flex:1}
.sh-field-input label{display:block;margin-bottom:4px}
.sh-field-input .description{color:#646970;font-size:13px;margin-top:4px}
.sh-field-input select{min-width:80px}
.sh-event{padding:16px 20px;border-bottom:1px solid #f0f0f1;display:flex;gap:12px}
.sh-event:hover{background:#f6f7f7}
.sh-event-avatar{width:36px;height:36px;border-radius:50%;background:#dcdcde;display:flex;align-items:center;justify-content:center;font-size:14px;color:#50575e;flex-shrink:0}
.sh-event-content{flex:1}
.sh-event-header{color:#646970;font-size:13px;margin-bottom:4px}
.sh-event-header .sh-user{color:#2271b1;font-weight:500}
.sh-event-header .sh-time{color:#787c82}
.sh-event-header .sh-logger{color:#787c82}
.sh-event-message{font-size:14px;color:#1d2327}
.sh-event-level{display:inline-block;padding:1px 6px;border-radius:3px;font-size:11px;font-weight:500;text-transform:uppercase;margin-left:8px}
.sh-level-info{background:#e7f5fe;color:#0a4b78}
.sh-level-warning{background:#fcf0e3;color:#6e3b00}
.sh-level-error,.sh-level-critical,.sh-level-emergency,.sh-level-alert{background:#fce4e4;color:#8a1116}
.sh-level-debug{background:#f0f0f1;color:#50575e}
.sh-level-notice{background:#e7f5fe;color:#0a4b78}
.sh-toolbar{display:flex;align-items:center;justify-content:space-between;padding:10px 20px;border-bottom:1px solid #c3c4c7;background:#f6f7f7}
.sh-toolbar-left{display:flex;align-items:center;gap:12px}
.sh-toolbar-right{display:flex;align-items:center;gap:8px}
.sh-event-count{font-weight:600;color:#1d2327}
.sh-events-list{background:#fff;border:1px solid #c3c4c7;border-radius:4px}
.sh-date-separator{padding:8px 20px;background:#f6f7f7;color:#646970;font-size:13px;font-weight:600;border-bottom:1px solid #f0f0f1}
.sh-pagination{display:flex;align-items:center;gap:8px;padding:12px 20px;border-top:1px solid #c3c4c7;background:#f6f7f7;justify-content:center}
.sh-pagination a{text-decoration:none;padding:4px 10px;border:1px solid #c3c4c7;border-radius:3px;color:#2271b1;background:#fff}
.sh-pagination a:hover{border-color:#2271b1;color:#135e96}
.sh-pagination .current{font-weight:600}
.sh-clear-btn{background:#d63638;color:#fff;border:none;padding:6px 14px;border-radius:3px;cursor:pointer;font-size:13px}
.sh-clear-btn:hover{background:#b32d2e}
.sh-sidebar{float:right;width:300px;margin-left:20px}
.sh-sidebar-box{border:1px solid #c3c4c7;border-radius:4px;background:#fff;padding:16px;margin-bottom:16px}
.sh-sidebar-box h3{margin:0 0 12px;font-size:14px}
.sh-stats{display:flex;gap:0;text-align:center}
.sh-stats div{flex:1;padding:8px 0}
.sh-stats .sh-stat-num{font-size:24px;font-weight:600;color:#2271b1}
.sh-stats .sh-stat-label{font-size:12px;color:#646970}
</style>`
}

// SettingsPage renders the settings page matching the PHP plugin's General tab.
func SettingsPage(settingsFields string, s Settings, menuSlug string) string {
	html := pageCSS()

	// Header bar
	html += `<div class="sh-header">`
	html += `<h1>` + shLogo() + ` Simple History</h1>`
	html += `<div class="sh-header-links">`
	html += `<a href="admin.php?page=` + EscAttr(menuSlug) + `">Event Log</a>`
	html += `</div></div>`

	// Tabs
	html += `<div class="sh-tabs">`
	html += `<a href="#" class="active">General</a>`
	html += `</div>`

	// Settings form
	html += `<div class="wrap">`
	html += `<form method="post" action="options.php">`
	html += settingsFields

	// Show history
	html += `<div class="sh-settings-section"><h2>General</h2>`

	html += `<div class="sh-field">`
	html += `<div class="sh-field-label">Show history</div>`
	html += `<div class="sh-field-input">`
	html += `<label><input type="checkbox" name="simple_history_show_on_dashboard" value="1"` + checked(s.ShowOnDashboard) + `> on the dashboard</label>`
	html += `<label><input type="checkbox" name="simple_history_show_in_admin_bar" value="1"` + checked(s.ShowInAdminBar) + `> in the admin bar</label>`
	html += `</div></div>`

	// History menu position
	html += `<div class="sh-field">`
	html += `<div class="sh-field-label">History menu position</div>`
	html += `<div class="sh-field-input">`
	html += `<label><input type="radio" name="simple_history_menu_page_location" value="top"` + radio(s.MenuPageLocation, "top") + `> Top of main menu</label>`
	html += `<label><input type="radio" name="simple_history_menu_page_location" value="bottom"` + radio(s.MenuPageLocation, "bottom") + `> Bottom of main menu</label>`
	html += `<label><input type="radio" name="simple_history_menu_page_location" value="inside_dashboard"` + radio(s.MenuPageLocation, "inside_dashboard") + `> Inside dashboard menu item</label>`
	html += `<label><input type="radio" name="simple_history_menu_page_location" value="inside_tools"` + radio(s.MenuPageLocation, "inside_tools") + `> Inside tools menu item</label>`
	html += `</div></div>`

	// Items per page
	html += `<div class="sh-field">`
	html += `<div class="sh-field-label">Items per page</div>`
	html += `<div class="sh-field-input">`
	html += `<div style="margin-bottom:8px;">Number of items per page on the log page`
	html += ` <select name="simple_history_pager_size">`
	for _, v := range []int{5, 10, 15, 20, 25, 30, 40, 50, 75, 100} {
		html += `<option value="` + itoa(v) + `"` + selected(s.PagerSize, v) + `>` + itoa(v) + `</option>`
	}
	html += `</select></div>`
	html += `<div>Number of items per page on the dashboard`
	html += ` <select name="simple_history_pager_size_dashboard">`
	for _, v := range []int{5, 10, 15, 20, 25, 30, 40, 50, 75, 100} {
		html += `<option value="` + itoa(v) + `"` + selected(s.PagerSizeDashboard, v) + `>` + itoa(v) + `</option>`
	}
	html += `</select></div>`
	html += `</div></div>`

	// Clear log
	html += `<div class="sh-field">`
	html += `<div class="sh-field-label">Clear log</div>`
	html += `<div class="sh-field-input">`
	html += `<p>Activity older than ` + itoa(s.RetentionDays) + ` days is automatically cleaned up to keep your database lean.</p>`
	html += `</div></div>`

	html += `</div>` // section

	html += `<p class="submit"><input type="submit" name="submit" id="submit" class="button button-primary" value="Save Changes"></p>`
	html += `</form></div>`
	return html
}

// LogPage renders the event log page matching the PHP plugin's style.
func LogPage(entries []LogEntry, total, page, perPage int, clearNonce, settingsURL string, retDays int, menuSlug string) string {
	html := pageCSS()

	// Header bar
	html += `<div class="sh-header">`
	html += `<h1>` + shLogo() + ` Simple History</h1>`
	html += `<div class="sh-header-links">`
	html += `<a href="` + EscAttr(settingsURL) + `">Settings</a>`
	html += `<span>History kept: ` + itoa(retDays) + ` days</span>`
	html += `</div></div>`

	// Toolbar
	html += `<div class="sh-toolbar">`
	html += `<div class="sh-toolbar-left">`
	html += `<span class="sh-event-count">` + itoa(total) + ` events</span>`
	html += `</div>`
	html += `<div class="sh-toolbar-right">`
	html += `<form method="post" style="margin:0;">`
	html += `<input type="hidden" name="action" value="simple_history_clear_log">`
	html += `<input type="hidden" name="_wpnonce" value="` + EscAttr(clearNonce) + `">`
	html += `<button type="submit" class="sh-clear-btn" onclick="return confirm('Are you sure you want to clear the log? This cannot be undone.');">Clear log now</button>`
	html += `</form>`
	html += `</div></div>`

	// Events list
	html += `<div class="sh-events-list">`

	if len(entries) == 0 {
		html += `<div class="sh-event"><div class="sh-event-content"><div class="sh-event-message">No events found.</div></div></div>`
	}

	lastDate := ""
	for _, e := range entries {
		date := e.Date
		if len(date) >= 10 {
			day := date[:10]
			if day != lastDate {
				html += `<div class="sh-date-separator">` + EscHTML(day) + `</div>`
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

		initiator := initiatorName(e.Initiator)
		if e.UserLogin != "" {
			initiator = EscHTML(e.UserLogin)
		}

		loggerLabel := loggerName(e.Logger)

		html += `<div class="sh-event">`
		html += `<div class="sh-event-avatar">` + avatarLetter(initiator) + `</div>`
		html += `<div class="sh-event-content">`
		html += `<div class="sh-event-header">`
		html += `<span class="sh-user">` + initiator + `</span>`
		html += ` <span class="sh-time">` + EscHTML(e.Date) + `</span>`
		html += ` <span class="sh-logger">Using ` + EscHTML(loggerLabel) + `</span>`
		html += `</div>`
		html += `<div class="sh-event-message">` + message
		html += `<span class="sh-event-level sh-level-` + EscAttr(e.Level) + `">` + EscHTML(e.Level) + `</span>`
		html += `</div>`
		html += `</div></div>`
	}

	html += `</div>` // events-list

	// Pagination
	totalPages := total / perPage
	if total%perPage != 0 {
		totalPages++
	}
	if totalPages > 1 {
		html += `<div class="sh-pagination">`
		if page > 1 {
			html += `<a href="?page=` + EscAttr(menuSlug) + `&paged=` + itoa(page-1) + `">Previous</a>`
		}
		html += `<span class="current">Page ` + itoa(page) + ` of ` + itoa(totalPages) + `</span>`
		if page < totalPages {
			html += `<a href="?page=` + EscAttr(menuSlug) + `&paged=` + itoa(page+1) + `">Next</a>`
		}
		html += `</div>`
	}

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
	b = append(b, '}')
	b = append(b, '}')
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

func shLogo() string {
	return `<svg width="24" height="24" viewBox="0 0 24 24" fill="none"><circle cx="12" cy="12" r="10" stroke="currentColor" stroke-width="2"/><polyline points="12,6 12,12 16,14" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/></svg>`
}
