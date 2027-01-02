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

// pageHeader renders the shared page header used on all Simple History pages.
func pageHeader(menuSlug, settingsURL string, retDays int, activeNav string) string {
	html := `<header class="sh-PageHeader">`
	html += `<div class="sh-PageHeader-titleGroup">`
	html += `<h1 class="sh-PageHeader-title"><a href="admin?page=` + EscAttr(menuSlug) + `" class="sh-PageHeader-titleLink">` + shLogoSVG() + ` Simple History</a></h1>`
	html += `<nav class="sh-PageHeader-settingsNav">`
	if activeNav == "settings" {
		html += `<a href="admin?page=` + EscAttr(menuSlug) + `" class="sh-PageHeader-settingsIcon"><span class="dashicons dashicons-list-view"></span> Event Log</a>`
	} else {
		html += `<a href="` + EscAttr(settingsURL) + `" class="sh-PageHeader-settingsIcon"><span class="dashicons dashicons-admin-generic"></span> Settings</a>`
	}
	html += `<div class="sh-HeaderStatus"><ul class="sh-HeaderStatus-zone">`
	html += `<li class="sh-HeaderStatus-item"><span class="sh-HeaderStatus-item-inner"><span class="dashicons dashicons-clock"></span> History kept: ` + itoa(retDays) + ` days</span></li>`
	html += `</ul></div>`
	html += `</nav></div></header>`
	return html
}

func shLogoSVG() string {
	return `<svg xmlns="http://www.w3.org/2000/svg" width="28" height="28" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><circle cx="12" cy="12" r="10"/><polyline points="12 6 12 12 16 14"/></svg>`
}

// LogPage renders the event log page matching the PHP plugin's full layout.
func LogPage(entries []LogEntry, total, page, perPage int, clearNonce, settingsURL string, retDays int, menuSlug string) string {
	html := pageHeader(menuSlug, settingsURL, retDays, "log")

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
	settingsURL := "admin?page=" + menuSlug
	html := pageHeader(menuSlug, settingsURL, s.RetentionDays, "settings")

	// Tabs matching PHP plugin's 7 settings tabs
	html += `<nav class="sh-SettingsTabs"><ul class="sh-SettingsTabs-tabs">`
	html += `<li><a href="#" class="sh-SettingsTabs-link is-active">General</a></li>`
	html += `<li><a href="#" class="sh-SettingsTabs-link">Email Reports</a></li>`
	html += `<li><a href="#" class="sh-SettingsTabs-link">Message Control</a></li>`
	html += `<li><a href="#" class="sh-SettingsTabs-link">Failed login attempts</a></li>`
	html += `<li><a href="#" class="sh-SettingsTabs-link">Alerts</a></li>`
	html += `<li><a href="#" class="sh-SettingsTabs-link">Log Forwarding</a></li>`
	html += `<li><a href="#" class="sh-SettingsTabs-link">Privacy &amp; Data</a></li>`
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
	case LoggerTheme:
		return "Themes"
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

// StatsPage renders the History Insights page matching the PHP plugin.
func StatsPage(entries []LogEntry, total int, settingsURL string, retDays int, menuSlug string) string {
	html := pageHeader(menuSlug, settingsURL, retDays, "stats")

	html += `<div class="wrap sh-StatsPage" style="margin-top:20px;">`
	html += `<div class="sh-StatsPage-grid" style="display:grid;grid-template-columns:repeat(3,1fr);gap:20px;margin-bottom:24px;">`

	// Stats cards
	html += statsCard("Total events", itoa(total), "All events in the database")
	userCount := countUniqueUsers(entries)
	html += statsCard("Total users", itoa(userCount), "Users with logged events")

	// Top user
	topUser, topCount := topUserByEvents(entries)
	html += statsCard("Most active user", EscHTML(topUser), itoa(topCount)+" events")

	html += `</div>`

	// Activity breakdown
	html += `<div class="sh-SettingsCard">`
	html += `<h2>Activity breakdown</h2>`
	html += `<table class="widefat striped"><thead><tr><th>Logger</th><th>Events</th><th>Percentage</th></tr></thead><tbody>`
	loggerCounts := countByLogger(entries)
	loggers := []string{LoggerPost, LoggerUser, LoggerPlugin, LoggerTheme, LoggerOptions, LoggerComment, LoggerTerm, LoggerMedia, LoggerSelf}
	for _, l := range loggers {
		c := loggerCounts[l]
		pct := 0
		if total > 0 {
			pct = c * 100 / total
		}
		html += `<tr><td>` + EscHTML(loggerName(l)) + `</td><td>` + itoa(c) + `</td><td>` + itoa(pct) + `%</td></tr>`
	}
	html += `</tbody></table>`
	html += `</div>`

	// Activity chart placeholder
	html += `<div class="sh-SettingsCard">`
	html += `<h2>Activity by date</h2>`
	html += `<canvas id="sh-stats-chart" width="800" height="300"></canvas>`
	html += `</div>`

	html += `</div>`
	return html
}

func statsCard(title, value, subtitle string) string {
	html := `<div class="sh-SettingsCard" style="text-align:center;padding:24px;">`
	html += `<div style="font-size:12px;color:#646970;text-transform:uppercase;margin-bottom:8px;">` + EscHTML(title) + `</div>`
	html += `<div style="font-size:36px;font-weight:600;color:#2271b1;margin-bottom:4px;">` + value + `</div>`
	html += `<div style="font-size:13px;color:#646970;">` + EscHTML(subtitle) + `</div>`
	html += `</div>`
	return html
}

func countUniqueUsers(entries []LogEntry) int {
	seen := map[string]bool{}
	for _, e := range entries {
		if e.UserID != "" {
			seen[e.UserID] = true
		}
	}
	return len(seen)
}

func topUserByEvents(entries []LogEntry) (string, int) {
	counts := map[string]int{}
	names := map[string]string{}
	for _, e := range entries {
		if e.UserID != "" {
			counts[e.UserID]++
			if e.UserLogin != "" {
				names[e.UserID] = e.UserLogin
			}
		}
	}
	bestID := ""
	bestN := 0
	for id, n := range counts {
		if n > bestN {
			bestID = id
			bestN = n
		}
	}
	name := names[bestID]
	if name == "" {
		name = "User #" + bestID
	}
	return name, bestN
}

func countByLogger(entries []LogEntry) map[string]int {
	m := map[string]int{}
	for _, e := range entries {
		m[e.Logger]++
	}
	return m
}

// ToolsPage renders the Export & Tools page.
func ToolsPage(settingsURL string, retDays int, menuSlug string) string {
	html := pageHeader(menuSlug, settingsURL, retDays, "tools")

	html += `<div class="wrap" style="margin-top:20px;">`

	// Export section
	html += `<div class="sh-SettingsCard">`
	html += `<h2><span class="dashicons dashicons-download"></span> Export</h2>`
	html += `<p>Export your event log as a CSV or JSON file for analysis, reporting, or backup purposes.</p>`
	html += `<p><em>Export functionality requires the Simple History Premium add-on.</em></p>`
	html += `</div>`

	// Tools section
	html += `<div class="sh-SettingsCard">`
	html += `<h2><span class="dashicons dashicons-admin-tools"></span> Tools</h2>`
	html += `<table class="form-table"><tbody>`
	html += `<tr><th>Database info</th><td>`
	html += `<p>Events are stored in the database and automatically cleaned up after ` + itoa(retDays) + ` days.</p>`
	html += `</td></tr>`
	html += `</tbody></table>`
	html += `</div>`

	html += `</div>`
	return html
}

// HelpPage renders the Help & Support page.
func HelpPage(settingsURL string, retDays int, menuSlug string) string {
	html := pageHeader(menuSlug, settingsURL, retDays, "help")

	html += `<div class="wrap" style="margin-top:20px;">`

	html += `<div class="sh-SettingsCard">`
	html += `<h2><span class="dashicons dashicons-sos"></span> Help &amp; Support</h2>`
	html += `<p>Simple History tracks changes made on your site, including post edits, user logins, plugin activations, and more.</p>`
	html += `<h3>Getting started</h3>`
	html += `<ul style="list-style:disc;padding-left:20px;">`
	html += `<li>Visit the <strong>Event Log</strong> to see recent changes on your site.</li>`
	html += `<li>Use the <strong>Settings</strong> page to configure what is tracked and how long events are kept.</li>`
	html += `<li>The <strong>History Insights</strong> page shows statistics about your site activity.</li>`
	html += `</ul>`
	html += `<h3>Support</h3>`
	html += `<p>For documentation and support, visit the <a href="https://simple-history.com/docs/" target="_blank" rel="noopener">Simple History documentation</a>.</p>`
	html += `</div>`

	html += `<div class="sh-SettingsCard">`
	html += `<h2><span class="dashicons dashicons-info"></span> System information</h2>`
	html += `<table class="form-table"><tbody>`
	html += `<tr><th>Plugin version</th><td>5.39.1 (HyScribe Go port)</td></tr>`
	html += `<tr><th>History retention</th><td>` + itoa(retDays) + ` days</td></tr>`
	html += `</tbody></table>`
	html += `</div>`

	html += `</div>`
	return html
}

// PromoPage renders the Get Premium page.
func PromoPage(settingsURL string, retDays int, menuSlug string) string {
	html := pageHeader(menuSlug, settingsURL, retDays, "promo")

	html += `<div class="wrap" style="margin-top:20px;">`

	html += `<div class="sh-SettingsCard" style="text-align:center;padding:40px;">`
	html += `<h2 style="font-size:24px;">Get Simple History Premium</h2>`
	html += `<p style="font-size:16px;color:#646970;max-width:600px;margin:16px auto;">Unlock powerful features to get more out of your activity log.</p>`
	html += `<ul style="list-style:none;padding:0;max-width:400px;margin:24px auto;text-align:left;">`
	html += `<li style="padding:8px 0;"><span class="dashicons dashicons-yes-alt" style="color:#3f9349;"></span> Export to CSV and JSON</li>`
	html += `<li style="padding:8px 0;"><span class="dashicons dashicons-yes-alt" style="color:#3f9349;"></span> Email reports</li>`
	html += `<li style="padding:8px 0;"><span class="dashicons dashicons-yes-alt" style="color:#3f9349;"></span> Message control</li>`
	html += `<li style="padding:8px 0;"><span class="dashicons dashicons-yes-alt" style="color:#3f9349;"></span> Failed login tracking</li>`
	html += `<li style="padding:8px 0;"><span class="dashicons dashicons-yes-alt" style="color:#3f9349;"></span> Alerts and notifications</li>`
	html += `<li style="padding:8px 0;"><span class="dashicons dashicons-yes-alt" style="color:#3f9349;"></span> Log forwarding</li>`
	html += `</ul>`
	html += `<p><a href="https://simple-history.com/add-ons/" target="_blank" rel="noopener" class="button button-primary button-hero">Learn more</a></p>`
	html += `</div>`

	html += `</div>`
	return html
}
