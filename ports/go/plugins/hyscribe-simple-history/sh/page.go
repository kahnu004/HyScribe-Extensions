// SPDX-License-Identifier: AGPL-3.0-or-later

package sh

import "sort"

// DefaultSettings returns the default settings matching the PHP plugin.
func DefaultSettings() Settings {
	return Settings{
		ShowOnDashboard:       true,
		ShowInAdminBar:        true,
		MenuPageLocation:      "top",
		PagerSize:             20,
		PagerSizeDashboard:    5,
		RetentionDays:         60,
		EmailReportEnabled:    false,
		EmailReportAdmin:      true,
		EmailReportRecipients: "",
	}
}

// pageCSS returns inline CSS as a fallback when the host does not serve
// assets.Register (v0.2.17 and earlier). Once the runtime serves asset
// enqueuing the original CSS files in public/ will take over.
func pageCSS() string {
	return `<style>
:root{--sh-color-gray:#c3c4c7;--sh-color-gray-2:#a7aaad;--sh-color-gray-3:#646970;--sh-color-gray-4:#ededed;--sh-color-green:#3f9349;--sh-color-separator:rgb(229,229,229);--sh-color-item-hover:#fafafa;--sh-color-white:#fff;--sh-font-size-small:0.75rem;--sh-font-size-normal:0.8125rem;--sh-spacing-small:0.5rem;--sh-spacing-medium:1rem;--sh-spacing-large:1.5rem;--sh-border-radius:4px}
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
.sh-SearchBar{background:#fff;padding:16px 20px;border-bottom:1px solid var(--sh-color-separator);display:flex;align-items:center;gap:12px;flex-wrap:wrap;margin:0 0 0 -20px}
.sh-SearchBar input[type="search"]{padding:6px 12px;border:1px solid var(--sh-color-gray);border-radius:var(--sh-border-radius);font-size:14px;width:300px;outline:none}
.sh-SearchBar input[type="search"]:focus{border-color:#2271b1;box-shadow:0 0 0 1px #2271b1}
.sh-SearchBar select{padding:6px 12px;border:1px solid var(--sh-color-gray);border-radius:var(--sh-border-radius);font-size:14px;background:#fff;min-width:150px}
.sh-SearchBar .button{padding:6px 16px;border:1px solid #2271b1;background:#2271b1;color:#fff;border-radius:var(--sh-border-radius);font-size:14px;cursor:pointer;font-weight:500}
.sh-SearchBar .button:hover{background:#135e96}
.sh-SearchBar .button-secondary{background:#fff;color:#1d2327;border-color:var(--sh-color-gray)}
.sh-SearchBar .button-secondary:hover{border-color:#2271b1;color:#2271b1}
.sh-Layout{display:flex;gap:20px;margin-top:16px}
.sh-Layout-main{flex:1;min-width:0}
.sh-Layout-sidebar{width:320px;flex-shrink:0}
@media(max-width:1200px){.sh-Layout{flex-direction:column}.sh-Layout-sidebar{width:100%}}
.sh-Toolbar{display:flex;align-items:center;justify-content:space-between;padding:10px 16px;background:#f6f7f7;border:1px solid var(--sh-color-separator);border-radius:var(--sh-border-radius) var(--sh-border-radius) 0 0;border-bottom:none}
.sh-Toolbar-left{display:flex;align-items:center;gap:16px}
.sh-Toolbar-right{display:flex;align-items:center;gap:8px}
.sh-Toolbar-count{font-weight:600;color:#1d2327;font-size:var(--sh-font-size-normal)}
.sh-ViewToggle{display:inline-flex;border:1px solid var(--sh-color-gray);border-radius:var(--sh-border-radius);overflow:hidden}
.sh-ViewToggle button{background:#fff;border:none;padding:4px 8px;cursor:pointer;color:var(--sh-color-gray-3);font-size:16px;line-height:1;border-right:1px solid var(--sh-color-gray)}
.sh-ViewToggle button:last-child{border-right:none}
.sh-ViewToggle button.active{background:#f0f0f1;color:#1d2327}
.sh-ClearBtn{background:#d63638;color:#fff;border:1px solid #d63638;padding:4px 12px;border-radius:var(--sh-border-radius);cursor:pointer;font-size:13px;text-decoration:none}
.sh-ClearBtn:hover{background:#b32d2e;border-color:#b32d2e;color:#fff}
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
.sh-Pagination{display:flex;align-items:center;gap:8px;padding:12px 16px;border-top:1px solid var(--sh-color-separator);background:#f6f7f7;justify-content:center;border:1px solid var(--sh-color-separator);border-top:none;border-radius:0 0 var(--sh-border-radius) var(--sh-border-radius)}
.sh-Pagination a{text-decoration:none;padding:4px 12px;border:1px solid var(--sh-color-gray);border-radius:3px;color:#2271b1;background:#fff;font-size:13px}
.sh-Pagination a:hover{border-color:#2271b1}
.sh-Pagination .current{font-weight:600;color:#1d2327;font-size:13px}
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

// pageHeader renders the shared page header matching the PHP plugin's sh-PageHeader.
func pageHeader(menuSlug, settingsURL string, retDays int, activeNav string) string {
	html := pageCSS()
	html += `<header class="sh-PageHeader">`
	html += `<div class="sh-PageHeader-titleGroup">`
	html += `<h1 class="sh-PageHeader-title"><a href="admin?page=` + EscAttr(menuSlug) + `" class="sh-PageHeader-titleLink">` + shLogoSVG() + ` Simple History</a></h1>`
	html += `<nav class="sh-PageHeader-settingsNav">`
	if activeNav == "settings" {
		html += `<a href="admin?page=` + EscAttr(menuSlug) + `" class="sh-PageHeader-settingsIcon"><span class="dashicons dashicons-list-view"></span> Event Log</a>`
	} else {
		html += `<a href="` + EscAttr(settingsURL) + `" class="sh-PageHeader-settingsIcon"><span class="dashicons dashicons-admin-generic"></span> Settings</a>`
	}
	html += `<div class="sh-HeaderStatus"><ul class="sh-HeaderStatus-zone">`
	html += `<li class="sh-HeaderStatus-item"><a href="` + EscAttr(settingsURL) + `" class="sh-HeaderStatus-item-inner"><span class="dashicons dashicons-clock"></span> History kept: ` + itoa(retDays) + ` days</a></li>`
	html += `<li class="sh-HeaderStatus-item"><a href="` + EscAttr(settingsURL) + `&tab=email_reports" class="sh-HeaderStatus-item-inner"><span class="dashicons dashicons-email"></span> Get weekly email reports</a></li>`
	html += `<li class="sh-HeaderStatus-item"><a href="` + EscAttr(settingsURL) + `&tab=alerts" class="sh-HeaderStatus-item-inner"><span class="dashicons dashicons-bell"></span> Alerts <span style="background:#2271b1;color:#fff;padding:0 6px;border-radius:3px;font-size:10px;margin-left:3px;">PREMIUM</span></a></li>`
	html += `<li class="sh-HeaderStatus-item"><a href="` + EscAttr(settingsURL) + `&tab=log_forwarding" class="sh-HeaderStatus-item-inner"><span class="dashicons dashicons-migrate"></span> Forward logs to a file</a></li>`
	html += `</ul></div>`
	html += `</nav></div>`
	// Get Premium link on the right
	html += `<a href="https://simple-history.com/add-ons/" target="_blank" rel="noopener" style="color:#dba617;text-decoration:none;font-weight:600;font-size:13px;white-space:nowrap;"><span class="dashicons dashicons-star-filled" style="color:#dba617;font-size:14px;"></span> Get Premium</a>`
	html += `</header>`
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

	// Toolbar matching PHP plugin
	html += `<div class="sh-Toolbar">`
	html += `<div class="sh-Toolbar-left"><span class="sh-Toolbar-count">` + itoa(total) + ` events</span></div>`
	html += `<div class="sh-Toolbar-right">`
	html += `<a href="#" class="sh-Toolbar-action" style="color:#646970;"><span class="dashicons dashicons-download" style="font-size:14px;width:14px;height:14px;"></span> Export</a>`
	html += `<a href="#" class="sh-Toolbar-action" style="color:#646970;"><span class="dashicons dashicons-bell" style="font-size:14px;width:14px;height:14px;"></span> Create alert</a>`
	html += `<a href="#" class="sh-Toolbar-action" style="color:#646970;"><span class="dashicons dashicons-plus-alt" style="font-size:14px;width:14px;height:14px;"></span> Add log entry</a>`
	html += `<a href="#" class="sh-Toolbar-action" style="color:#646970;"><span class="dashicons dashicons-share" style="font-size:14px;width:14px;height:14px;"></span> Share view</a>`
	html += `<div class="sh-ViewToggle">`
	html += `<button class="active" title="Detailed view"><span class="dashicons dashicons-editor-alignleft"></span></button>`
	html += `<button title="Compact view"><span class="dashicons dashicons-list-view"></span></button>`
	html += `<button title="Grid view"><span class="dashicons dashicons-grid-view"></span></button>`
	html += `<button title="Table view"><span class="dashicons dashicons-editor-table"></span></button>`
	html += `</div>`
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

		// User display: "username (email)" matching PHP plugin format
		avatarName := initiatorName(e.Initiator)
		userDisplay := avatarName
		if e.UserLogin != "" {
			avatarName = e.UserLogin
			userDisplay = EscHTML(e.UserLogin)
			if e.UserEmail != "" {
				userDisplay += ` (` + EscHTML(e.UserEmail) + `)`
			}
		} else if e.UserID != "" {
			userDisplay = "User #" + EscHTML(e.UserID)
		}

		loggerLabel := loggerName(e.Logger)

		// Date display: "Today HH:MM" or the full date
		dateDisplay := EscHTML(e.Date)
		if len(e.Date) > 10 {
			dateDisplay = EscHTML(e.Date[:10]) + ` ` + EscHTML(e.Date[11:])
		}

		// Build context details (Caption, Size, etc.)
		var details []string
		for _, c := range e.Contexts {
			switch c.Key {
			case "post_new_status", "post_old_status":
				// skip internal keys
			case "_message_key", "_user_id", "_user_login", "_user_email", "_server_remote_addr":
				// skip internal context
			case "post_type", "post_id", "plugin_slug", "term_id", "term_taxonomy", "comment_id":
				// skip IDs shown in message
			default:
				if c.Value != "" && c.Key != "plugin_name" && c.Key != "post_title" &&
					c.Key != "attachment_title" && c.Key != "term_name" &&
					c.Key != "user_login" && c.Key != "failed_login_username" &&
					c.Key != "new_theme" && c.Key != "old_theme" {
					details = append(details, EscHTML(c.Key)+" &nbsp;"+EscHTML(c.Value))
				}
			}
		}

		// Action links based on logger type
		var actions string
		switch e.Logger {
		case LoggerPost:
			actions = `<span style="color:#646970;font-size:12px;"><span class="dashicons dashicons-visibility" style="font-size:12px;width:12px;height:12px;"></span> View post &nbsp; <span class="dashicons dashicons-admin-links" style="font-size:12px;width:12px;height:12px;"></span> All posts</span>`
		case LoggerPlugin:
			actions = `<span style="color:#646970;font-size:12px;"><span class="dashicons dashicons-info" style="font-size:12px;width:12px;height:12px;"></span> Plugin info &nbsp; <span class="dashicons dashicons-admin-plugins" style="font-size:12px;width:12px;height:12px;"></span> All plugins</span>`
		case LoggerMedia:
			actions = `<span style="color:#646970;font-size:12px;"><span class="dashicons dashicons-edit" style="font-size:12px;width:12px;height:12px;"></span> Edit attachment &nbsp; <span class="dashicons dashicons-visibility" style="font-size:12px;width:12px;height:12px;"></span> View attachment &nbsp; <span class="dashicons dashicons-admin-media" style="font-size:12px;width:12px;height:12px;"></span> All media</span>`
		case LoggerComment:
			actions = `<span style="color:#646970;font-size:12px;"><span class="dashicons dashicons-admin-comments" style="font-size:12px;width:12px;height:12px;"></span> View comment</span>`
		case LoggerUser:
			actions = `<span style="color:#646970;font-size:12px;"><span class="dashicons dashicons-admin-users" style="font-size:12px;width:12px;height:12px;"></span> View profile</span>`
		}

		html += `<li class="sh-Event">`
		html += `<div class="sh-Event-avatar">` + avatarLetter(avatarName) + `</div>`
		html += `<div class="sh-Event-body">`
		html += `<div class="sh-Event-header">`
		html += `<a href="#">` + userDisplay + `</a>`
		html += ` &middot; <span>` + dateDisplay + `</span>`
		html += ` &middot; <span>Using ` + EscHTML(loggerLabel) + `</span>`
		html += `</div>`
		html += `<div class="sh-Event-message">` + message
		html += ` <span class="sh-Level sh-Level--` + EscAttr(e.Level) + `">` + EscHTML(e.Level) + `</span>`
		html += `</div>`
		if len(details) > 0 {
			for _, d := range details {
				html += `<div style="color:#646970;font-size:12px;margin-top:4px;">` + d + `</div>`
			}
		}
		if actions != "" {
			html += `<div style="margin-top:6px;">` + actions + `</div>`
		}
		html += `</div>`
		html += `<div style="color:#c3c4c7;cursor:pointer;font-size:20px;padding:4px;" title="More options">&hellip;</div>`
		html += `</li>`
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

	// Sidebar matching PHP plugin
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

	// Daily activity chart placeholder
	html += `<p style="color:#646970;font-size:12px;margin-bottom:4px;">Daily activity over last 30 days</p>`
	html += `<div style="height:80px;background:linear-gradient(to top,#f0f0f1 0%,transparent 100%);border-radius:4px;margin-bottom:16px;position:relative;">`
	html += `<div style="position:absolute;bottom:0;right:0;width:12%;height:70%;background:#f0a030;border-radius:2px 2px 0 0;"></div>`
	html += `<div style="position:absolute;bottom:0;right:14%;width:12%;height:30%;background:#2271b1;border-radius:2px 2px 0 0;"></div>`
	html += `</div>`

	// Most active users
	if len(entries) > 0 {
		topUser, topCount := topUserByEvents(entries)
		html += `<p style="color:#646970;font-size:12px;margin-bottom:8px;">Most active users in last 30 days</p>`
		html += `<div style="display:flex;align-items:center;gap:8px;margin-bottom:12px;">`
		html += `<div class="sh-Event-avatar" style="width:32px;height:32px;min-width:32px;font-size:12px;">` + avatarLetter(topUser) + `</div>`
		html += `<a href="#" style="color:#2271b1;text-decoration:none;font-size:13px;">` + EscHTML(topUser) + `</a>`
		html += `<span style="color:#646970;font-size:12px;">(` + itoa(topCount) + `)</span>`
		html += `</div>`
	}

	html += `<p class="sh-info"><strong>` + itoa(total) + ` events</strong> in database. Events auto-removed after <a href="` + EscAttr(settingsURL) + `">` + itoa(retDays) + ` days</a>.</p>`

	// See all History Insights button
	html += `<a href="?page=simple_history_stats_page" style="display:block;text-align:center;background:#2271b1;color:#fff;padding:10px;border-radius:4px;text-decoration:none;font-weight:500;margin-top:12px;">See all History Insights</a>`
	html += `</div>`

	// Tips card
	html += `<div class="sh-SidebarCard">`
	html += `<p style="font-size:13px;color:#646970;"><span class="dashicons dashicons-lightbulb" style="color:#dba617;font-size:14px;width:14px;height:14px;"></span> <strong>Tip:</strong> Developers can fetch events over the REST API. Try the /wp-json/simple-history/v1/events endpoint. <a href="https://simple-history.com/docs/api/" target="_blank" rel="noopener">REST API endpoints</a></p>`
	html += `</div>`

	html += `</div>` // end sidebar
	html += `</div>` // end layout

	return html
}

// SettingsPage renders the settings page with tab switching.
func SettingsPage(settingsFields string, s Settings, menuSlug, activeTab, adminEmail string) string {
	settingsURL := "admin?page=simple_history_settings_page"
	html := pageHeader(menuSlug, settingsURL, s.RetentionDays, "settings")

	// Tab definitions matching PHP plugin
	type tabDef struct{ id, label string }
	tabs := []tabDef{
		{"general", "General"},
		{"email_reports", "Email Reports"},
		{"message_control", "Message Control"},
		{"failed_logins", "Failed login attempts"},
		{"alerts", "Alerts"},
		{"log_forwarding", "Log Forwarding"},
		{"privacy", "Privacy &amp; Data"},
		{"licences", "Licences"},
	}

	html += `<nav class="sh-SettingsTabs"><ul class="sh-SettingsTabs-tabs">`
	for _, t := range tabs {
		cls := "sh-SettingsTabs-link"
		if t.id == activeTab {
			cls += " is-active"
		}
		html += `<li><a href="` + EscAttr(settingsURL+"&tab="+t.id) + `" class="` + cls + `">` + t.label + `</a></li>`
	}
	html += `</ul></nav>`

	html += `<div class="wrap" style="margin-top:20px;">`

	switch activeTab {
	case "general":
		html += settingsTabGeneral(settingsFields, s)
	case "email_reports":
		html += settingsTabEmailReports(settingsFields, s, adminEmail)
	case "message_control":
		html += settingsTabMessageControl()
	case "failed_logins":
		html += settingsTabFailedLogins()
	case "alerts":
		html += settingsTabAlerts()
	case "log_forwarding":
		html += settingsTabLogForwarding()
	case "privacy":
		html += settingsTabPrivacy(s)
	case "licences":
		html += settingsTabLicences()
	default:
		html += settingsTabGeneral(settingsFields, s)
	}

	html += `</div>`
	return html
}

func settingsTabGeneral(settingsFields string, s Settings) string {
	html := `<form method="post" action="options.php">`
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

	html += `<tr><th scope="row">Retention period</th><td>`
	html += `<p>Number of days to keep history entries before they are automatically removed.</p>`
	html += `<select name="simple_history_retention_days">`
	for _, v := range []int{7, 14, 30, 60, 90, 120, 180, 365} {
		html += `<option value="` + itoa(v) + `"` + selected(s.RetentionDays, v) + `>` + itoa(v) + ` days</option>`
	}
	html += `</select>`
	html += `</td></tr>`

	html += `<tr><th scope="row">Clear log</th><td>`
	html += `<p>Activity older than ` + itoa(s.RetentionDays) + ` days is automatically cleaned up to keep your database lean.</p>`
	html += `</td></tr>`

	html += `</tbody></table></div>`
	html += `<p class="submit"><input type="submit" name="submit" id="submit" class="button button-primary" value="Save Changes"></p>`
	html += `</form>`
	return html
}

func settingsTabEmailReports(settingsFields string, s Settings, adminEmail string) string {
	html := `<form method="post" action="options.php">`
	html += settingsFields
	html += `<div class="sh-SettingsCard">`
	html += `<h2><span class="dashicons dashicons-email"></span> Email Reports (Weekly Activity Digest)</h2>`
	html += `<p style="color:#646970;">Stay on top of your site without logging in.</p>`
	html += `<table class="form-table"><tbody>`

	// Enable section
	html += `<tr><th scope="row"><span class="dashicons dashicons-email-alt" style="color:#646970;margin-right:6px;"></span> Enable</th><td>`
	html += `<label><input type="checkbox" name="simple_history_email_report_enabled" value="1"` + checked(s.EmailReportEnabled) + `> Enable weekly digest</label>`
	html += `<p style="margin-top:12px;">Every Monday, get a summary of:</p>`
	html += `<ul style="list-style:none;padding:0;margin:8px 0;">`
	html += `<li style="padding:4px 0;"><span class="dashicons dashicons-yes" style="color:#3f9349;"></span> Total event count and daily breakdown</li>`
	html += `<li style="padding:4px 0;"><span class="dashicons dashicons-yes" style="color:#3f9349;"></span> Number of posts and pages created or updated</li>`
	html += `<li style="padding:4px 0;"><span class="dashicons dashicons-yes" style="color:#3f9349;"></span> Login statistics (successful and failed)</li>`
	html += `<li style="padding:4px 0;"><span class="dashicons dashicons-yes" style="color:#3f9349;"></span> User creation and profile update counts</li>`
	html += `<li style="padding:4px 0;"><span class="dashicons dashicons-yes" style="color:#3f9349;"></span> Plugin activation and deactivation counts</li>`
	html += `<li style="padding:4px 0;"><span class="dashicons dashicons-yes" style="color:#3f9349;"></span> WordPress core update count</li>`
	html += `</ul>`
	html += `</td></tr>`

	// Recipients section
	html += `<tr><th scope="row"><span class="dashicons dashicons-groups" style="color:#646970;margin-right:6px;"></span> Recipients</th><td>`
	adminLabel := "Site admin"
	if adminEmail != "" {
		adminLabel = "Site admin (" + EscHTML(adminEmail) + ")"
	}
	html += `<label><input type="checkbox" name="simple_history_email_report_include_admin" value="1"` + checked(s.EmailReportAdmin) + `> ` + adminLabel + `</label>`
	html += `<p style="color:#646970;margin-top:4px;">Follows the admin email in <a href="options-general.php">Settings &rarr; General</a>.</p>`
	html += `<p style="margin-top:12px;">Also send to</p>`
	html += `<textarea name="simple_history_email_report_recipients" rows="3" cols="40" style="width:100%;max-width:400px;" placeholder="One email address per line.">` + EscHTML(s.EmailReportRecipients) + `</textarea>`
	html += `<p style="color:#646970;">One email address per line.</p>`
	html += `</td></tr>`

	// Preview section
	html += `<tr><th scope="row"><span class="dashicons dashicons-visibility" style="color:#646970;margin-right:6px;"></span> Preview</th><td>`
	html += `<p><a href="#">Show email preview</a> | <a href="#">Send test email</a></p>`
	html += `<p style="color:#646970;margin-top:8px;"><span class="dashicons dashicons-lightbulb" style="font-size:14px;width:14px;height:14px;"></span> Pro tip: The digest helps you catch unauthorized changes even when you're away from your site.</p>`
	html += `</td></tr>`

	html += `</tbody></table></div>`
	html += `<p class="submit"><input type="submit" name="submit" id="submit" class="button button-primary" value="Save Changes"></p>`
	html += `</form>`
	return html
}

// premiumBanner renders a premium feature banner matching the PHP plugin.
func premiumBanner(icon, title, body, campaign string) string {
	html := `<div class="sh-SettingsCard" style="background:#f0f6fc;border-color:#72aee6;margin-bottom:20px;">`
	html += `<div style="display:flex;align-items:flex-start;gap:12px;">`
	html += `<span class="dashicons ` + EscAttr(icon) + `" style="font-size:24px;color:#2271b1;margin-top:2px;"></span>`
	html += `<div><strong>` + title + ` <span style="background:#2271b1;color:#fff;padding:1px 8px;border-radius:3px;font-size:11px;vertical-align:middle;">Premium</span></strong>`
	html += `<p style="margin:6px 0 8px;color:#1d2327;">` + body + `</p>`
	html += `<a href="https://simple-history.com/add-ons/premium/?utm_source=wpadmin&amp;utm_campaign=` + EscAttr(campaign) + `" target="_blank" rel="noopener" style="color:#2271b1;font-weight:500;">Upgrade to Premium &rarr;</a>`
	html += `</div></div></div>`
	return html
}

// premiumCTA renders the bottom upgrade call-to-action.
func premiumCTA(title, body, campaign string) string {
	html := `<div class="sh-SettingsCard" style="text-align:center;padding:32px;margin-top:24px;">`
	html += `<h3>` + EscHTML(title) + ` <span style="background:#2271b1;color:#fff;padding:1px 8px;border-radius:3px;font-size:11px;vertical-align:middle;">Premium</span></h3>`
	html += `<p style="color:#646970;max-width:500px;margin:8px auto 16px;">` + EscHTML(body) + `</p>`
	html += `<a href="https://simple-history.com/add-ons/premium/?utm_source=wpadmin&amp;utm_campaign=` + EscAttr(campaign) + `" target="_blank" rel="noopener" class="button button-primary">` + EscHTML(title) + ` &rarr;</a>`
	html += `</div>`
	return html
}

func settingsTabMessageControl() string {
	html := `<div class="sh-SettingsCard">`
	html += `<h2><span class="dashicons dashicons-filter"></span> Message Control</h2>`
	html += `<p>Control which events are logged by enabling or disabling individual loggers. Reduce noise and focus on what matters most to you.</p>`
	html += `</div>`

	html += premiumBanner("dashicons-filter", "Control what gets logged",
		"Enable or disable loggers to focus on the events that matter most. Reduce database size and keep your log clean.",
		"message_control_preview_banner")

	// Inert preview of logger table
	html += `<div class="sh-SettingsCard" style="opacity:0.6;pointer-events:none;">`
	html += `<p><strong>12 enabled</strong> loggers. <strong>2 disabled</strong> loggers.</p>`
	html += `<table class="widefat striped"><thead><tr><th>Logger</th><th style="width:100px;">Status</th></tr></thead><tbody>`
	loggers := [][3]string{
		{"User Logger", "Logs user logins, logouts, and profile changes", "Enabled"},
		{"Post Logger", "Logs post and page create, update, delete", "Enabled"},
		{"Plugin Logger", "Logs plugin activations and deactivations", "Enabled"},
		{"Theme Logger", "Logs theme switches and customizer changes", "Enabled"},
		{"Media Logger", "Logs media uploads and deletions", "Disabled"},
		{"Options Logger", "Logs changes to WordPress options", "Enabled"},
		{"Comments Logger", "Logs comment status changes and deletions", "Disabled"},
	}
	for _, l := range loggers {
		status := `<span style="color:#3f9349;">&#10003; ` + l[2] + `</span>`
		if l[2] == "Disabled" {
			status = `<span style="color:#646970;">&minus; ` + l[2] + `</span>`
		}
		html += `<tr><td><strong>` + l[0] + `</strong><br><span style="color:#646970;font-size:12px;">` + l[1] + `</span></td><td>` + status + `</td></tr>`
	}
	html += `</tbody></table></div>`

	html += premiumCTA("Unlock Message Control",
		"Enable or disable individual loggers to control exactly what events are recorded in your activity log.",
		"message_control_settings_teaser")
	return html
}

func settingsTabFailedLogins() string {
	html := `<div class="sh-SettingsCard">`
	html += `<h2><span class="dashicons dashicons-lock"></span> Failed Login Attempts</h2>`
	html += `<p>Control how failed login attempts are logged. Reduce log noise from brute force attacks while still catching important security events.</p>`
	html += `</div>`

	html += premiumBanner("dashicons-shield", "Smart login attempt logging",
		"Stop your log from being flooded by brute force attacks. Configure intelligent limits for failed login logging.",
		"failed_logins_preview_banner")

	// Inert preview form
	html += `<div class="sh-SettingsCard" style="opacity:0.6;pointer-events:none;">`
	html += `<table class="form-table"><tbody>`

	html += `<tr><th scope="row">Existing users</th><td>`
	html += `<p style="margin-top:0;">Failed login attempts to existing users</p>`
	html += `<label><input type="radio" disabled checked> Log all attempts (default behavior)</label><br>`
	html += `<label><input type="radio" disabled> Don't log</label><br>`
	html += `<label><input type="radio" disabled> Stop logging after 5 consecutive failed attempts</label>`
	html += `</td></tr>`

	html += `<tr><th scope="row">Non-existing users</th><td>`
	html += `<p style="margin-top:0;">Failed login attempts to non-existing users</p>`
	html += `<label><input type="radio" disabled> Log all attempts (default behavior)</label><br>`
	html += `<label><input type="radio" disabled> Don't log</label><br>`
	html += `<label><input type="radio" disabled checked> Stop logging after 5 consecutive failed attempts</label>`
	html += `</td></tr>`

	html += `<tr><th scope="row">Combine attempts</th><td>`
	html += `<p style="margin-top:0;">If both existing users and non-existing users are set to stop logging after 5 consecutive failed attempts, enabling this setting means that the count will be combined for both existing and non-existing users.</p>`
	html += `<label><input type="checkbox" disabled checked> Combine consecutive failed attempts</label>`
	html += `</td></tr>`

	html += `</tbody></table>`
	html += `<p><button type="button" class="button button-primary" disabled>Save Changes</button></p>`
	html += `</div>`

	html += premiumCTA("Unlock Failed Login Controls",
		"Prevent log flooding from brute force attacks with smart controls for failed login attempt logging.",
		"failed_logins_settings_teaser")
	return html
}

func settingsTabAlerts() string {
	html := `<div class="sh-SettingsCard">`
	html += `<h2><span class="dashicons dashicons-bell"></span> Alerts</h2>`
	html += `<p>Get notified when important events happen on your site.</p>`
	html += `</div>`

	html += premiumBanner("dashicons-bell", "Get notified when it matters",
		"Receive instant alerts via Email, Slack, Discord, or Telegram when critical events happen on your site.",
		"alerts_preview_banner")

	// Destinations preview
	html += `<div class="sh-SettingsCard" style="opacity:0.6;pointer-events:none;">`
	html += `<h3><span class="dashicons dashicons-migrate" style="color:#646970;"></span> Destinations</h3>`
	html += `<p style="color:#646970;">Configure where your alerts will be sent. Add multiple destinations and reuse them across different alert rules.</p>`

	dests := [][3]string{
		{"Email", "dashicons-email", "Configure email recipients for alerts"},
		{"Slack", "dashicons-format-chat", "Configure Slack webhooks for alerts"},
		{"Discord", "dashicons-games", "Configure Discord webhooks for alerts"},
		{"Telegram", "dashicons-admin-site-alt3", "Configure Telegram bot for alerts"},
	}
	for _, d := range dests {
		html += `<div style="border:1px solid #e5e5e5;border-radius:4px;padding:16px;margin-bottom:12px;">`
		html += `<h4 style="margin:0 0 4px;"><span class="dashicons ` + d[1] + `" style="color:#646970;margin-right:4px;"></span> ` + d[0] + `</h4>`
		html += `<p style="color:#646970;margin:0 0 8px;">` + d[2] + `</p>`
		html += `<button type="button" class="button" disabled>+ Add ` + d[0] + `</button>`
		html += `</div>`
	}
	html += `</div>`

	// Presets preview
	html += `<div class="sh-SettingsCard" style="opacity:0.6;pointer-events:none;">`
	html += `<h3><span class="dashicons dashicons-star-filled" style="color:#646970;"></span> Presets</h3>`
	html += `<p style="color:#646970;">Get started quickly with pre-configured alert rules for common scenarios.</p>`
	presets := [][2]string{
		{"Security Alerts", "New, edited &amp; deleted users, role changes, password resets, theme &amp; plugin file edits"},
		{"Content Changes", "New, edited &amp; deleted posts and pages, media changes"},
		{"WordPress &amp; Plugin Updates", "Core, plugin &amp; theme installs, updates, activations"},
	}
	for _, p := range presets {
		html += `<div style="border:1px solid #e5e5e5;border-radius:4px;padding:16px;margin-bottom:12px;">`
		html += `<h4 style="margin:0 0 4px;"><span class="dashicons dashicons-shield" style="color:#646970;margin-right:4px;"></span> ` + p[0] + `</h4>`
		html += `<p style="color:#646970;margin:0;">` + p[1] + `</p>`
		html += `</div>`
	}
	html += `</div>`

	html += premiumCTA("Unlock Alerts &amp; Notifications",
		"Get instant notifications via Email, Slack, Discord, or Telegram when important events happen.",
		"alerts_settings_teaser")
	return html
}

func settingsTabLogForwarding() string {
	html := `<div class="sh-SettingsCard">`
	html += `<h2><span class="dashicons dashicons-migrate"></span> Log Forwarding</h2>`
	html += `<p>Store events outside the WordPress database for backup, monitoring, or compliance.</p>`
	html += `<p style="background:#e7f5fe;padding:8px 12px;border-radius:4px;color:#0a4b78;font-size:13px;"><span class="dashicons dashicons-info" style="font-size:14px;width:14px;height:14px;"></span> Log Forwarding is a beta feature. Share feedback at contact@simple-history.com</p>`
	html += `</div>`

	// Syslog teaser
	html += `<div class="sh-SettingsCard" style="opacity:0.6;pointer-events:none;">`
	html += `<h3>Syslog <span style="background:#2271b1;color:#fff;padding:1px 8px;border-radius:3px;font-size:11px;">Premium</span></h3>`
	html += `<p style="color:#646970;">Stream events to syslog for centralized monitoring and SIEM integration.</p>`
	html += `<table class="form-table"><tbody>`
	html += `<tr><th>Status</th><td><label><input type="checkbox" disabled> Enable Syslog forwarding</label></td></tr>`
	html += `<tr><th>Mode</th><td>`
	html += `<label><input type="radio" disabled checked> Local syslog</label> <span style="color:#646970;">Writes to this server's system log</span><br>`
	html += `<label><input type="radio" disabled> Remote syslog (UDP)</label> <span style="color:#646970;">Fastest, no delivery confirmation</span><br>`
	html += `<label><input type="radio" disabled> Remote syslog (TCP)</label> <span style="color:#646970;">Reliable, confirms delivery</span>`
	html += `</td></tr>`
	html += `<tr><th>Server</th><td><input type="text" disabled placeholder="syslog.example.com" style="width:200px;"> Port: <input type="number" disabled value="514" style="width:70px;"> Timeout: <input type="number" disabled value="5" style="width:60px;"> sec</td></tr>`
	html += `</tbody></table></div>`

	// Remote Database teaser
	html += `<div class="sh-SettingsCard" style="opacity:0.6;pointer-events:none;">`
	html += `<h3>Remote Database <span style="background:#2271b1;color:#fff;padding:1px 8px;border-radius:3px;font-size:11px;">Premium</span></h3>`
	html += `<p style="color:#646970;">Store events in a separate MySQL/MariaDB database for tamper-proof auditing and compliance.</p>`
	html += `<table class="form-table"><tbody>`
	html += `<tr><th>Status</th><td><label><input type="checkbox" disabled> Enable External Database forwarding</label></td></tr>`
	html += `<tr><th>Server</th><td><input type="text" disabled placeholder="example.com" style="width:200px;"> Port: <input type="number" disabled value="3306" style="width:70px;"> Timeout: <input type="number" disabled value="5" style="width:60px;"> sec</td></tr>`
	html += `<tr><th>Auth</th><td>Username: <input type="text" disabled style="width:150px;"> Password: <input type="password" disabled style="width:150px;"></td></tr>`
	html += `<tr><th>Database</th><td>Name: <input type="text" disabled placeholder="audit_logs" style="width:150px;"> Table: <input type="text" disabled value="simple_history_events" style="width:180px;"></td></tr>`
	html += `</tbody></table></div>`

	html += premiumCTA("Unlock Syslog Integration",
		"Stream events to syslog or store in a remote database for centralized monitoring and compliance.",
		"syslog_channel_teaser")
	return html
}

func settingsTabLicences() string {
	html := `<div class="sh-SettingsCard">`
	html += `<h2><span class="dashicons dashicons-awards"></span> License information for add-ons</h2>`
	html += `<p>Enter your license key(s) to activate and retrieve updates for your add-on plugins.</p>`
	html += `<p>Don't have any add-ons yet? Visit <a href="https://simple-history.com/add-ons/" target="_blank" rel="noopener">simple-history.com/add-ons</a> to see available add-ons.</p>`
	html += `</div>`

	html += `<div class="sh-SettingsCard">`
	html += `<h3><span class="dashicons dashicons-admin-network" style="color:#646970;"></span> License Keys</h3>`
	html += `<p>No add-ons activated.</p>`
	html += `<p>If you have bought an add-on then install and activate the add-on and then return here to enter the license key.</p>`
	html += `<p><a href="https://simple-history.com/support/add-ons/how-to-install/" target="_blank" rel="noopener">How to install an add-on</a></p>`
	html += `</div>`

	html += `<div class="sh-SettingsCard">`
	html += `<h3><span class="dashicons dashicons-admin-links" style="color:#646970;"></span> Sites and Billing</h3>`
	html += `<p>Manage licences and download your add-ons at the <a href="https://app.lemonsqueezy.com/my-orders/" target="_blank" rel="noopener">My orders</a> page.</p>`
	html += `<p>Manage subscriptions and billing for your add-ons at the <a href="https://simple-history.lemonsqueezy.com/billing" target="_blank" rel="noopener">Customer portal</a>.</p>`
	html += `</div>`
	return html
}

func settingsTabPrivacy(s Settings) string {
	html := `<div class="sh-SettingsCard">`
	html += `<h2><span class="dashicons dashicons-shield"></span> Compliance</h2>`
	html += `<p>Simple History is registered with WordPress's personal-data tools, Tools &rarr; Export Personal Data and Tools &rarr; Erase Personal Data.</p>`
	html += `<p>An export includes the activity the person performed, and activity about them performed by others, for example an admin editing their profile or failed logins to their account. Other people's names and email addresses are left out.</p>`
	html += `<p>An erasure removes the person's name, username, email address, role, IP address and browser details from the activity they performed, and their email address from activity about them by others. The log entries are kept, so the log still shows what happened.</p>`
	html += `<p>An erasure can't be undone. If the log might be needed as evidence, export it first under Simple History &rarr; Export &amp; Tools.</p>`
	html += `</div>`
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
