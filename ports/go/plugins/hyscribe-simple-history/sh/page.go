// SPDX-License-Identifier: AGPL-3.0-or-later

package sh

import "sort"

// DefaultSettings returns the default settings.
func DefaultSettings() Settings {
	return Settings{
		ShowOnDashboard:    true,
		ShowAsPage:         true,
		ShowInAdminBar:     true,
		PagerSize:          20,
		PagerSizeDashboard: 5,
		EnableRSSFeed:      false,
		RetentionDays:      60,
	}
}

// SettingsPage renders the settings page HTML.
func SettingsPage(nonce, settingsFields string, s Settings) string {
	html := `<div class="wrap"><h1>Simple History Settings</h1>`
	html += `<form method="post" action="options.php">`
	html += settingsFields
	html += `<table class="form-table" role="presentation"><tbody>`

	html += formCheckbox("simple_history_show_on_dashboard", "Show on dashboard", s.ShowOnDashboard)
	html += formCheckbox("simple_history_show_as_page", "Show as a page", s.ShowAsPage)
	html += formCheckbox("simple_history_show_in_admin_bar", "Show in admin bar", s.ShowInAdminBar)
	html += formSelect("simple_history_pager_size", "Items per page", s.PagerSize,
		[]int{5, 10, 15, 20, 25, 30, 40, 50, 75, 100})
	html += formSelect("simple_history_pager_size_dashboard", "Items per page on dashboard", s.PagerSizeDashboard,
		[]int{5, 10, 15, 20, 25, 30, 40, 50, 75, 100})
	html += formSelect("simple_history_retention_days", "Days to keep history", s.RetentionDays,
		[]int{7, 14, 30, 60, 90, 120, 180, 365})
	html += formCheckbox("simple_history_enable_rss_feed", "Enable RSS feed", s.EnableRSSFeed)

	html += `</tbody></table>`
	html += `<p class="submit"><input type="submit" name="submit" id="submit" class="button button-primary" value="Save Changes"></p>`
	html += `</form></div>`
	return html
}

// LogPage renders the main log page HTML with server-rendered events.
func LogPage(entries []LogEntry, total, page, perPage int, clearNonce string) string {
	html := `<div class="wrap"><h1>Simple History</h1>`

	// Clear log button
	html += `<form method="post" style="margin-bottom:1em;">`
	html += `<input type="hidden" name="action" value="simple_history_clear_log">`
	html += `<input type="hidden" name="_wpnonce" value="` + EscAttr(clearNonce) + `">`
	html += `<input type="submit" class="button" value="Clear log" onclick="return confirm('Are you sure you want to clear the log?');">`
	html += `</form>`

	if len(entries) == 0 {
		html += `<p>No events found.</p>`
		html += `</div>`
		return html
	}

	html += `<table class="widefat striped"><thead><tr>`
	html += `<th>Date</th><th>Initiator</th><th>Logger</th><th>Level</th><th>Message</th><th>Occasions</th>`
	html += `</tr></thead><tbody>`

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

		initiatorLabel := initiatorName(e.Initiator)
		if e.UserLogin != "" {
			initiatorLabel = EscHTML(e.UserLogin)
		}

		levelClass := "level-" + EscAttr(e.Level)
		loggerLabel := loggerName(e.Logger)

		html += `<tr class="` + levelClass + `">`
		html += `<td>` + EscHTML(e.Date) + `</td>`
		html += `<td>` + initiatorLabel + `</td>`
		html += `<td>` + EscHTML(loggerLabel) + `</td>`
		html += `<td>` + EscHTML(e.Level) + `</td>`
		html += `<td>` + message + `</td>`
		html += `<td>`
		if e.Occasions > 1 {
			html += itoa(e.Occasions) + `&nbsp;occasions`
		}
		html += `</td>`
		html += `</tr>`
	}

	html += `</tbody></table>`

	// Pagination
	totalPages := total / perPage
	if total%perPage != 0 {
		totalPages++
	}
	if totalPages > 1 {
		html += `<div class="tablenav"><div class="tablenav-pages">`
		html += `<span class="displaying-num">` + itoa(total) + ` items</span>`
		html += `<span class="pagination-links">`
		if page > 1 {
			html += `<a class="prev-page button" href="?page=simple_history_page&paged=` + itoa(page-1) + `">&laquo; Previous</a> `
		}
		html += `<span class="paging-input">` + itoa(page) + ` of ` + itoa(totalPages) + `</span>`
		if page < totalPages {
			html += ` <a class="next-page button" href="?page=simple_history_page&paged=` + itoa(page+1) + `">Next &raquo;</a>`
		}
		html += `</span></div></div>`
	}

	html += `</div>`
	return html
}

// DashboardWidget renders the dashboard widget HTML.
func DashboardWidget(entries []LogEntry) string {
	if len(entries) == 0 {
		return `<p>No events logged yet.</p>`
	}
	var html string
	html += `<table class="widefat striped"><tbody>`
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
			initiator = EscHTML(e.UserLogin) + ": "
		}
		html += `<tr><td><span style="color:#999;">` + EscHTML(e.Date) + `</span> `
		html += initiator + message
		html += `</td></tr>`
	}
	html += `</tbody></table>`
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

	// Context as a sorted object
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

// EventsToJSON converts a slice of LogEntry to a JSON array.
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

// SettingsLink returns the HTML for the settings link on the plugins page.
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

func formCheckbox(name, label string, checked bool) string {
	c := ""
	if checked {
		c = ` checked="checked"`
	}
	return `<tr><th scope="row">` + EscHTML(label) + `</th><td><input type="checkbox" name="` +
		EscAttr(name) + `" value="1"` + c + `></td></tr>`
}

func formSelect(name, label string, current int, values []int) string {
	html := `<tr><th scope="row">` + EscHTML(label) + `</th><td><select name="` + EscAttr(name) + `">`
	for _, v := range values {
		sel := ""
		if v == current {
			sel = ` selected="selected"`
		}
		html += `<option value="` + itoa(v) + `"` + sel + `>` + itoa(v) + `</option>`
	}
	html += `</select></td></tr>`
	return html
}
