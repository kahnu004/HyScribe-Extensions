// SPDX-License-Identifier: AGPL-3.0-or-later

// HyScribe Simple History: Simple History 5.39.1's audit logging, its admin
// page, dashboard widget, REST API, settings page, and database purge cron.
// The plugin's own logic is in package sh; this file wires it to the host.
package main

import (
	"hyscribe-simple-history/hs"
	"hyscribe-simple-history/sh"
)

// Option names, matching the original plugin exactly for migration.
const (
	optShowOnDashboard  = "simple_history_show_on_dashboard"
	optShowAsPage       = "simple_history_show_as_page"
	optShowInAdminBar   = "simple_history_show_in_admin_bar"
	optMenuPageLocation = "simple_history_menu_page_location"
	optPagerSize        = "simple_history_pager_size"
	optPagerSizeDash    = "simple_history_pager_size_dashboard"
	optEnableRSS        = "simple_history_enable_rss_feed"
	optRSSSecret        = "simple_history_rss_secret"
	optRetentionDays    = "simple_history_retention_days"
	optDBVersion        = "simple_history_db_version"
	optInstallDate      = "simple_history_install_date_gmt"
	optTotalEvents      = "simple_history_total_logged_events_count"
	optDetectiveMode    = "simple_history_detective_mode_enabled"
	optExperimental     = "simple_history_experimental_features_enabled"
	optReactions        = "simple_history_reactions_enabled"
	optWelcomeSeen      = "simple_history_welcome_message_seen"
	optEmailEnabled     = "simple_history_email_report_enabled"
	optEmailAdmin       = "simple_history_email_report_include_admin"
	optEmailRecipients  = "simple_history_email_report_recipients"

	// Menu slugs matching the PHP plugin exactly.
	menuPageSlug     = "simple_history_admin_menu_page"
	settingsPageSlug = "simple_history_settings_page"
	statsPageSlug    = "simple_history_stats_page"
	toolsPageSlug    = "simple_history_tools"
	helpPageSlug     = "simple_history_help_support"
	promoPageSlug    = "simple_history_promo_upsell"

	settingsGroup    = "simple_history_settings_group"
	cronPurgeHook    = "simple_history/maybe_purge_db"
	restNamespace    = "simple-history/v1"
	clearNonceAction = "simple_history_clear_log"

	dbVersion = "10"

	// Table names (without prefix), matching original.
	tableEvents   = "simple_history"
	tableContexts = "simple_history_contexts"
)

// All option names the plugin uses (for uninstall cleanup).
var allOptions = []string{
	optShowOnDashboard, optShowAsPage, optShowInAdminBar, optMenuPageLocation,
	optPagerSize, optPagerSizeDash, optEnableRSS, optRSSSecret,
	optRetentionDays, optDBVersion, optInstallDate, optTotalEvents,
	optDetectiveMode, optExperimental, optReactions, optWelcomeSeen,
	"simple_history_auto_backfill_pending",
	"simple_history_auto_backfill_status",
	"simple_history_manual_backfill_status",
	"simple_history_core_files_integrity_results",
	"simple_history_email_report_enabled",
	"simple_history_email_report_recipients",
	"simple_history_email_report_include_admin",
	"simple_history_mail_failures",
	"simple_history_mail_failure_window",
	"simple_history_channel_file",
	"sh_core_failed_login_count",
	"sh_core_failed_login_total_suppressed",
}

// Callback numbers, the same in every instance.
const (
	cbLogPage uint32 = iota
	cbLoadLogPage
	cbSettingsPage
	cbLoadSettingsPage
	cbSanitize
	cbDashboardWidget
	cbSettingsLink
	cbTransitionPostStatus
	cbDeletePost
	cbUserLogin
	cbUserLogout
	cbLoginFailed
	cbActivatedPlugin
	cbDeactivatedPlugin
	cbUpdatedOption
	cbTransitionCommentStatus
	cbDeleteComment
	cbCreatedTerm
	cbDeletedTerm
	cbEditedTerm
	cbAddAttachment
	cbDeleteAttachment
	cbPurgeCron
	cbRestGetEvents
	cbRestGetEventsPerm
	cbAdminEnqueue
	cbStatsPage
	cbToolsPage
	cbHelpPage
	cbPromoPage
	cbSwitchTheme
	cbRestGetStatsSummary
	cbRestGetStatsSummaryPerm
	cbRestGetSearchOptions
	cbRestGetSearchOptionsPerm
)

func main() {}

func init() {
	p := hs.Plugin{
		Init:      register,
		Activate:  activate,
		Upgrade:   upgrade,
		Uninstall: uninstall,
		Callbacks: []hs.Callback{
			cbLogPage:                  logPage,
			cbLoadLogPage:              loadLogPage,
			cbSettingsPage:             settingsPage,
			cbLoadSettingsPage:         loadSettingsPage,
			cbSanitize:                 sanitize,
			cbDashboardWidget:          dashboardWidget,
			cbSettingsLink:             settingsLink,
			cbTransitionPostStatus:     transitionPostStatus,
			cbDeletePost:               deletePost,
			cbUserLogin:                userLogin,
			cbUserLogout:               userLogout,
			cbLoginFailed:              loginFailed,
			cbActivatedPlugin:          activatedPlugin,
			cbDeactivatedPlugin:        deactivatedPlugin,
			cbUpdatedOption:            updatedOption,
			cbTransitionCommentStatus:  transitionCommentStatus,
			cbDeleteComment:            deleteComment,
			cbCreatedTerm:              createdTerm,
			cbDeletedTerm:              deletedTerm,
			cbEditedTerm:               editedTerm,
			cbAddAttachment:            addAttachment,
			cbDeleteAttachment:         deleteAttachment,
			cbPurgeCron:                purgeCron,
			cbRestGetEvents:            restGetEvents,
			cbRestGetEventsPerm:        restGetEventsPerm,
			cbAdminEnqueue:             adminEnqueue,
			cbStatsPage:                statsPage,
			cbToolsPage:                toolsPage,
			cbHelpPage:                 helpPage,
			cbPromoPage:                promoPage,
			cbSwitchTheme:              switchTheme,
			cbRestGetStatsSummary:      restGetStatsSummary,
			cbRestGetStatsSummaryPerm:  restGetStatsSummaryPerm,
			cbRestGetSearchOptions:     restGetSearchOptions,
			cbRestGetSearchOptionsPerm: restGetSearchOptionsPerm,
		},
	}
	hs.Export(p)
}

func register() error {
	// The load-action hook names depend on the page hook suffix WordPress
	// generates: "toplevel_page_<slug>" for a top-level menu, and
	// "<parent-slug>_page_<slug>" for a submenu.
	loadEventLog := "load-toplevel_page_" + menuPageSlug
	loadSettings := "load-simple-history_page_" + settingsPageSlug

	steps := []func() error{
		// Admin pages: top-level "Simple History" with Event Log as first submenu
		func() error {
			return hs.AddMenuPage("", "Simple History", "Simple History", "manage_options",
				menuPageSlug, cbLogPage, "dashicons-backup")
		},
		// Submenus matching PHP plugin hierarchy
		func() error {
			return hs.AddMenuPage(menuPageSlug, "Settings", "Settings", "manage_options",
				settingsPageSlug, cbSettingsPage, "")
		},
		func() error {
			return hs.AddMenuPage(menuPageSlug, "History Insights", "History Insights", "manage_options",
				statsPageSlug, cbStatsPage, "")
		},
		func() error {
			return hs.AddMenuPage(menuPageSlug, "Export & Tools", "Export & Tools", "manage_options",
				toolsPageSlug, cbToolsPage, "")
		},
		func() error {
			return hs.AddMenuPage(menuPageSlug, "Help & Support", "Help & Support", "manage_options",
				helpPageSlug, cbHelpPage, "")
		},
		func() error {
			return hs.AddMenuPage(menuPageSlug, "Get Premium", "Get Premium", "manage_options",
				promoPageSlug, cbPromoPage, "")
		},
		func() error { return hs.AddAction(loadEventLog, cbLoadLogPage, 10, 0) },
		func() error { return hs.AddAction(loadSettings, cbLoadSettingsPage, 10, 0) },

		// Enqueue styles and scripts on our admin pages
		func() error { return hs.AddAction("admin_enqueue_scripts", cbAdminEnqueue, 10, 1) },

		// Settings registration
		func() error { return hs.RegisterSetting(settingsGroup, optShowOnDashboard, cbSanitize) },
		func() error { return hs.RegisterSetting(settingsGroup, optShowInAdminBar, cbSanitize) },
		func() error { return hs.RegisterSetting(settingsGroup, optMenuPageLocation, cbSanitize) },
		func() error { return hs.RegisterSetting(settingsGroup, optPagerSize, cbSanitize) },
		func() error { return hs.RegisterSetting(settingsGroup, optPagerSizeDash, cbSanitize) },
		func() error { return hs.RegisterSetting(settingsGroup, optRetentionDays, cbSanitize) },
		func() error { return hs.RegisterSetting(settingsGroup, optEmailEnabled, cbSanitize) },
		func() error { return hs.RegisterSetting(settingsGroup, optEmailAdmin, cbSanitize) },
		func() error { return hs.RegisterSetting(settingsGroup, optEmailRecipients, cbSanitize) },

		// Plugin action links
		func() error {
			return hs.AddFilter("plugin_action_links_simple-history/index.php", cbSettingsLink, 10, 1)
		},

		// Post logger
		func() error { return hs.AddAction("transition_post_status", cbTransitionPostStatus, 10, 3) },
		func() error { return hs.AddAction("delete_post", cbDeletePost, 10, 1) },

		// User logger
		func() error { return hs.AddAction("wp_login", cbUserLogin, 10, 2) },
		func() error { return hs.AddAction("wp_logout", cbUserLogout, 10, 1) },
		func() error { return hs.AddAction("wp_login_failed", cbLoginFailed, 10, 1) },

		// Plugin logger
		func() error { return hs.AddAction("activated_plugin", cbActivatedPlugin, 10, 1) },
		func() error { return hs.AddAction("deactivated_plugin", cbDeactivatedPlugin, 10, 1) },

		// Options logger
		func() error { return hs.AddAction("updated_option", cbUpdatedOption, 10, 3) },

		// Comment logger
		func() error {
			return hs.AddAction("transition_comment_status", cbTransitionCommentStatus, 10, 3)
		},
		func() error { return hs.AddAction("delete_comment", cbDeleteComment, 10, 1) },

		// Term logger
		func() error { return hs.AddAction("created_term", cbCreatedTerm, 10, 3) },
		func() error { return hs.AddAction("delete_term", cbDeletedTerm, 10, 4) },
		func() error { return hs.AddAction("edited_term", cbEditedTerm, 10, 3) },

		// Media logger
		func() error { return hs.AddAction("add_attachment", cbAddAttachment, 10, 1) },
		func() error { return hs.AddAction("delete_attachment", cbDeleteAttachment, 10, 1) },

		// Theme logger
		func() error { return hs.AddAction("switch_theme", cbSwitchTheme, 10, 2) },

		// Purge cron
		func() error { return hs.AddAction(cronPurgeHook, cbPurgeCron, 10, 0) },

		// REST API
		func() error {
			return hs.RegisterRoute(restNamespace, "/events", []string{"GET"},
				cbRestGetEvents, cbRestGetEventsPerm,
				`{"page":{"type":"integer","default":1},"per_page":{"type":"integer","default":20},"search":{"type":"string","default":""},"loggers":{"type":"string","default":""},"log_levels":{"type":"string","default":""}}`)
		},
		func() error {
			return hs.RegisterRoute(restNamespace, "/stats/summary", []string{"GET"},
				cbRestGetStatsSummary, cbRestGetStatsSummaryPerm, `{}`)
		},
		func() error {
			return hs.RegisterRoute(restNamespace, "/search-options", []string{"GET"},
				cbRestGetSearchOptions, cbRestGetSearchOptionsPerm, `{}`)
		},
	}

	// Admin bar "View History" node (conditional on option)
	showInAdminBar := true
	if v, ok, _ := hs.GetOption(optShowInAdminBar); ok {
		showInAdminBar = fromHost(v) == "1"
	}
	if showInAdminBar {
		steps = append(steps, func() error {
			return hs.AddBarNode("simple-history-view-history", "site-name",
				"View History", "admin.php?page="+menuPageSlug, "edit_posts", "admin", 40)
		})
	}

	// Dashboard widget (conditional on option)
	if v, ok, _ := hs.GetOption(optShowOnDashboard); ok && fromHost(v) == "1" {
		steps = append(steps, func() error {
			return hs.AddDashboardWidget("simple_history_dashboard_widget",
				"Simple History", cbDashboardWidget, "manage_options", "normal", "core")
		})
	}

	for _, step := range steps {
		if err := step(); err != nil {
			return err
		}
	}

	// Schedule purge cron if not scheduled
	if hs.NextScheduled(cronPurgeHook) == 0 {
		_ = hs.Schedule(hs.Time()+3600, "daily", cronPurgeHook)
	}

	return nil
}

func activate() error {
	return createTables()
}

func upgrade(prev string) error {
	return createTables()
}

func uninstall() error {
	eventsTable := hs.Table(tableEvents)
	contextsTable := hs.Table(tableContexts)
	_ = hs.DropTable(contextsTable)
	_ = hs.DropTable(eventsTable)

	for _, name := range allOptions {
		_ = hs.DeleteOption(name)
	}
	hs.Unschedule(cronPurgeHook)
	return nil
}

func createTables() error {
	eventsTable := hs.Table(tableEvents)
	contextsTable := hs.Table(tableContexts)
	cc := hs.CharsetCollate()

	if err := hs.DBDelta(sh.CreateEventsSQL(eventsTable, cc)); err != nil {
		return err
	}
	if err := hs.DBDelta(sh.CreateContextsSQL(contextsTable, cc)); err != nil {
		return err
	}

	_ = hs.UpdateOption(optDBVersion, hs.Text(dbVersion))

	if _, ok, _ := hs.GetOption(optInstallDate); !ok {
		_ = hs.AddOption(optInstallDate, hs.Text(hs.CurrentTimeMySQL()))
	}

	// Defaults matching PHP plugin
	defaults := [][2]string{
		{optShowOnDashboard, "1"},
		{optShowAsPage, "1"},
		{optShowInAdminBar, "1"},
		{optMenuPageLocation, "top"},
		{optPagerSize, "20"},
		{optPagerSizeDash, "5"},
		{optRetentionDays, "60"},
		{optEnableRSS, "0"},
		{optDetectiveMode, "0"},
		{optExperimental, "0"},
		{optReactions, "1"},
		{optWelcomeSeen, "seen"},
	}
	for _, d := range defaults {
		_ = hs.AddOption(d[0], hs.Text(d[1]))
	}

	return nil
}

// fromHost converts a host value to a string, handling all value kinds.
func fromHost(v hs.Value) string {
	switch v.F0 {
	case hs.KindText:
		return v.F3
	case hs.KindJSON:
		return v.F3
	case hs.KindInt:
		return intStr64(v.F1)
	case hs.KindBool:
		if v.F1 != 0 {
			return "1"
		}
		return ""
	case hs.KindFloat:
		return floatStr(v.F2)
	}
	return ""
}

func intStr64(n int64) string {
	if n == 0 {
		return "0"
	}
	var buf [20]byte
	i := len(buf)
	neg := n < 0
	if neg {
		n = -n
	}
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	if neg {
		i--
		buf[i] = '-'
	}
	return string(buf[i:])
}

func floatStr(f float64) string {
	return intStr64(int64(f))
}

func atoi(s string) int {
	n := 0
	for _, c := range s {
		if c < '0' || c > '9' {
			break
		}
		n = n*10 + int(c-'0')
	}
	return n
}

// logEvent records one event to the database.
func logEvent(logger, level, message string, contexts []sh.Context) {
	eventsTable := hs.Table(tableEvents)
	contextsTable := hs.Table(tableContexts)
	now := hs.CurrentTimeMySQL()
	occasionsID := logger + ":" + message

	userID := hs.CurrentUser()
	if userID > 0 {
		uid := intStr64(userID)
		contexts = append(contexts, sh.Context{Key: "_user_id", Value: uid})
		// Get user info via user meta (nickname) and the users table
		if nick := hs.UserMeta(userID, "nickname"); nick != "" {
			contexts = append(contexts, sh.Context{Key: "_user_login", Value: nick})
		}
		// Try the users table for email
		uSQL := "SELECT user_email FROM " + hs.Table("users") + " WHERE ID = " + uid
		uRows, _, _ := hs.QueryNoArgs(uSQL)
		if len(uRows) > 0 {
			if v := uRows[0]["user_email"]; v != "" {
				contexts = append(contexts, sh.Context{Key: "_user_email", Value: v})
			}
		}
	}

	ip := hs.Server("REMOTE_ADDR")
	if ip != "" {
		contexts = append(contexts, sh.Context{Key: "_server_remote_addr", Value: maskIP(ip)})
	}

	contexts = append(contexts, sh.Context{Key: "_message_key", Value: message})

	rows, insertID, err := hs.Query(sh.InsertEventSQL(eventsTable),
		hs.Text(now), hs.Text(logger), hs.Text(level),
		hs.Text(message), hs.Text(occasionsID), hs.Text(sh.InitiatorUser))
	_ = rows
	if err != nil || insertID == 0 {
		return
	}

	for _, ctx := range contexts {
		_, _, _ = hs.Query(sh.InsertContextSQL(contextsTable),
			hs.Int(int64(insertID)), hs.Text(ctx.Key), hs.Text(ctx.Value))
	}
}

func maskIP(ip string) string {
	for i := len(ip) - 1; i >= 0; i-- {
		if ip[i] == '.' {
			return ip[:i] + ".0"
		}
		if ip[i] == ':' {
			return ip[:i] + ":0"
		}
	}
	return ip
}

// queryEvents fetches events from the database.
func queryEvents(q sh.LogQuery) sh.LogResult {
	eventsTable := hs.Table(tableEvents)
	contextsTable := hs.Table(tableContexts)

	if q.PerPage <= 0 {
		q.PerPage = 20
	}
	if q.Page <= 0 {
		q.Page = 1
	}

	countRows, _, _ := hs.QueryNoArgs(sh.CountEventsSQL(eventsTable))
	total := 0
	if len(countRows) > 0 {
		total = atoi(countRows[0]["cnt"])
	}

	sqlStr, _ := sh.SelectEventsSQL(eventsTable, q)
	rows, _, _ := hs.QueryNoArgs(sqlStr)

	entries := make([]sh.LogEntry, 0, len(rows))
	for _, row := range rows {
		entry := sh.LogEntry{
			Event: sh.Event{
				ID:          row["id"],
				Date:        row["date"],
				Logger:      row["logger"],
				Level:       row["level"],
				Message:     row["message"],
				OccasionsID: row["occasionsID"],
				Initiator:   row["initiator"],
			},
			Occasions: 1,
		}

		// Use QueryNoArgs with the ID embedded directly: the ID is an integer
		// from the database so it is safe to embed. Bound-param SELECT may not
		// be served on all runtime versions.
		eid := intStr64(int64(atoi(entry.ID)))
		ctxSQL := "SELECT context_key, value FROM " + contextsTable + " WHERE history_id = " + eid
		ctxRows, _, _ := hs.QueryNoArgs(ctxSQL)
		for _, cr := range ctxRows {
			entry.Contexts = append(entry.Contexts, sh.Context{Key: cr["context_key"], Value: cr["value"]})
			if cr["context_key"] == "_user_id" {
				entry.UserID = cr["value"]
			}
			if cr["context_key"] == "_server_remote_addr" {
				entry.IPAddress = cr["value"]
			}
			if cr["context_key"] == "_user_login" {
				entry.UserLogin = cr["value"]
			}
			if cr["context_key"] == "_user_email" {
				entry.UserEmail = cr["value"]
			}
		}

		// For events without stored login, try user meta then users table
		if entry.UserID != "" && entry.UserLogin == "" {
			uid := int64(atoi(entry.UserID))
			if nick := hs.UserMeta(uid, "nickname"); nick != "" {
				entry.UserLogin = nick
			}
			if entry.UserEmail == "" {
				uSQL := "SELECT user_email FROM " + hs.Table("users") + " WHERE ID = " + intStr64(uid)
				uRows, _, _ := hs.QueryNoArgs(uSQL)
				if len(uRows) > 0 {
					if v := uRows[0]["user_email"]; v != "" {
						entry.UserEmail = v
					}
				}
			}
		}

		entries = append(entries, entry)
	}

	totalPages := total / q.PerPage
	if total%q.PerPage != 0 {
		totalPages++
	}

	return sh.LogResult{
		Entries:    entries,
		Total:      total,
		TotalPages: totalPages,
		Page:       q.Page,
	}
}

// Page callbacks

func loadLogPage(args []hs.Value) (hs.Value, error) {
	raw := hs.PostJSON()
	if raw == "" || raw == "{}" {
		return hs.Null(), nil
	}
	action := extractJSONField(raw, "action")
	if action != "simple_history_clear_log" {
		return hs.Null(), nil
	}
	nonce := extractJSONField(raw, "_wpnonce")
	if !hs.VerifyNonce(nonce, clearNonceAction) {
		return hs.Null(), hs.WPDie("The link you followed has expired.", "Something went wrong.", 403)
	}
	if !hs.Can("manage_options") {
		return hs.Null(), nil
	}

	eventsTable := hs.Table(tableEvents)
	contextsTable := hs.Table(tableContexts)
	stmts := sh.ClearSQL(eventsTable, contextsTable)
	_, _, _ = hs.QueryNoArgs(stmts[0])
	_, _, _ = hs.QueryNoArgs(stmts[1])
	logEvent(sh.LoggerSelf, sh.LevelInfo, "cleared_log", nil)

	return hs.Null(), nil
}

func logPage([]hs.Value) (hs.Value, error) {
	perPage := 20
	if v, ok, _ := hs.GetOption(optPagerSize); ok {
		if n := atoi(fromHost(v)); n > 0 {
			perPage = n
		}
	}

	page := 1
	uri := hs.Server("REQUEST_URI")
	if p := extractQueryParam(uri, "paged"); p != "" {
		if n := atoi(p); n > 0 {
			page = n
		}
	}

	retDays := 60
	if v, ok, _ := hs.GetOption(optRetentionDays); ok {
		if n := atoi(fromHost(v)); n > 0 {
			retDays = n
		}
	}

	result := queryEvents(sh.LogQuery{Page: page, PerPage: perPage})
	clearNonce := hs.CreateNonce(clearNonceAction)
	settingsURL, _ := hs.Get("admin_url", hs.Text("admin.php?page="+settingsPageSlug))
	html := sh.LogPage(result.Entries, result.Total, result.Page, perPage, clearNonce,
		fromHost(settingsURL), retDays, menuPageSlug)
	return hs.Text(html), nil
}

func loadSettingsPage([]hs.Value) (hs.Value, error) {
	return hs.Null(), nil
}

func settingsPage([]hs.Value) (hs.Value, error) {
	s := loadSettings()
	settingsFields := hs.SettingsFields(settingsGroup)
	uri := hs.Server("REQUEST_URI")
	tab := extractQueryParam(uri, "tab")
	if tab == "" {
		tab = "general"
	}
	// Read the site admin email from the admin_email option (declared in
	// the manifest's [capabilities] options).
	adminEmail := ""
	if v, ok, _ := hs.GetOption("admin_email"); ok {
		adminEmail = fromHost(v)
	}
	html := sh.SettingsPage(settingsFields, s, menuPageSlug, tab, adminEmail)
	return hs.Text(html), nil
}

func sanitize(args []hs.Value) (hs.Value, error) {
	if !hs.Can("manage_options") {
		if len(args) > 0 {
			return args[0], nil
		}
		return hs.Null(), nil
	}
	if len(args) > 0 {
		return args[0], nil
	}
	return hs.Null(), nil
}

func dashboardWidget([]hs.Value) (hs.Value, error) {
	perPage := 5
	if v, ok, _ := hs.GetOption(optPagerSizeDash); ok {
		if n := atoi(fromHost(v)); n > 0 {
			perPage = n
		}
	}
	result := queryEvents(sh.LogQuery{Page: 1, PerPage: perPage})
	html := sh.DashboardWidget(result.Entries)
	return hs.Text(html), nil
}

func settingsLink(args []hs.Value) (hs.Value, error) {
	raw := ""
	if len(args) > 0 {
		raw = trimJSON(fromHost(args[0]))
	}
	adminURL, _ := hs.Get("admin_url", hs.Text("admin.php?page="+menuPageSlug))
	link := sh.JSONString(sh.SettingsLink(fromHost(adminURL)))
	if raw == "" || raw == "{}" || raw == "[]" {
		return hs.JSON(`{"settings":` + link + `}`), nil
	}
	if len(raw) > 1 && raw[len(raw)-1] == '}' {
		return hs.JSON(`{"settings":` + link + `,` + raw[1:]), nil
	}
	if len(raw) > 1 && raw[len(raw)-1] == ']' {
		return hs.JSON(`[` + link + `,` + raw[1:]), nil
	}
	return hs.JSON(`{"settings":` + link + `}`), nil
}

// Logger callbacks (unchanged from before)

func transitionPostStatus(args []hs.Value) (hs.Value, error) {
	if len(args) < 3 {
		return hs.Null(), nil
	}
	newStatus := fromHost(args[0])
	oldStatus := fromHost(args[1])
	postID := fromHost(args[2])

	if newStatus == oldStatus || newStatus == "auto-draft" || oldStatus == "auto-draft" || newStatus == "inherit" {
		return hs.Null(), nil
	}

	postTitle := hostText("get_post_field", hs.Text("post_title"), hs.Int(int64(atoi(postID))))
	postType := hostText("get_post_field", hs.Text("post_type"), hs.Int(int64(atoi(postID))))

	var msgKey string
	switch {
	case oldStatus == "new" || oldStatus == "auto-draft":
		msgKey = "post_created"
	case newStatus == "trash":
		msgKey = "post_trashed"
	case oldStatus == "trash":
		msgKey = "post_restored"
	default:
		msgKey = "post_updated"
	}

	logEvent(sh.LoggerPost, sh.LevelInfo, msgKey, []sh.Context{
		{Key: "post_id", Value: postID},
		{Key: "post_type", Value: postType},
		{Key: "post_title", Value: postTitle},
		{Key: "post_new_status", Value: newStatus},
		{Key: "post_old_status", Value: oldStatus},
	})
	return hs.Null(), nil
}

func deletePost(args []hs.Value) (hs.Value, error) {
	if len(args) < 1 {
		return hs.Null(), nil
	}
	postID := fromHost(args[0])
	postTitle := hostText("get_post_field", hs.Text("post_title"), hs.Int(int64(atoi(postID))))
	postType := hostText("get_post_field", hs.Text("post_type"), hs.Int(int64(atoi(postID))))
	if postType == "revision" || postType == "nav_menu_item" {
		return hs.Null(), nil
	}
	logEvent(sh.LoggerPost, sh.LevelInfo, "post_deleted", []sh.Context{
		{Key: "post_id", Value: postID},
		{Key: "post_type", Value: postType},
		{Key: "post_title", Value: postTitle},
	})
	return hs.Null(), nil
}

func userLogin(args []hs.Value) (hs.Value, error) {
	if len(args) < 1 {
		return hs.Null(), nil
	}
	logEvent(sh.LoggerUser, sh.LevelInfo, "user_logged_in", []sh.Context{
		{Key: "user_login", Value: fromHost(args[0])},
	})
	return hs.Null(), nil
}

func userLogout(args []hs.Value) (hs.Value, error) {
	logEvent(sh.LoggerUser, sh.LevelInfo, "user_logged_out", nil)
	return hs.Null(), nil
}

func loginFailed(args []hs.Value) (hs.Value, error) {
	if len(args) < 1 {
		return hs.Null(), nil
	}
	logEvent(sh.LoggerUser, sh.LevelWarning, "user_unknown_login_failed", []sh.Context{
		{Key: "failed_login_username", Value: fromHost(args[0])},
	})
	return hs.Null(), nil
}

func activatedPlugin(args []hs.Value) (hs.Value, error) {
	if len(args) < 1 {
		return hs.Null(), nil
	}
	pf := fromHost(args[0])
	logEvent(sh.LoggerPlugin, sh.LevelInfo, "plugin_activated", []sh.Context{
		{Key: "plugin_name", Value: pf}, {Key: "plugin_slug", Value: pf},
	})
	return hs.Null(), nil
}

func deactivatedPlugin(args []hs.Value) (hs.Value, error) {
	if len(args) < 1 {
		return hs.Null(), nil
	}
	pf := fromHost(args[0])
	logEvent(sh.LoggerPlugin, sh.LevelInfo, "plugin_deactivated", []sh.Context{
		{Key: "plugin_name", Value: pf}, {Key: "plugin_slug", Value: pf},
	})
	return hs.Null(), nil
}

func updatedOption(args []hs.Value) (hs.Value, error) {
	if len(args) < 1 {
		return hs.Null(), nil
	}
	name := fromHost(args[0])
	if isOwnOption(name) || isTransientOption(name) {
		return hs.Null(), nil
	}
	logEvent(sh.LoggerOptions, sh.LevelInfo, "option_updated", []sh.Context{
		{Key: "option", Value: name},
	})
	return hs.Null(), nil
}

func transitionCommentStatus(args []hs.Value) (hs.Value, error) {
	if len(args) < 3 {
		return hs.Null(), nil
	}
	newStatus := fromHost(args[0])
	oldStatus := fromHost(args[1])
	commentID := fromHost(args[2])
	if newStatus == oldStatus {
		return hs.Null(), nil
	}

	postTitle := ""
	cpid := hostText("get_comment_field", hs.Text("comment_post_ID"), hs.Int(int64(atoi(commentID))))
	if cpid != "" {
		postTitle = hostText("get_post_field", hs.Text("post_title"), hs.Int(int64(atoi(cpid))))
	}

	var msgKey string
	switch newStatus {
	case "approved":
		msgKey = "comment_status_approve"
	case "unapproved":
		msgKey = "comment_status_hold"
	case "spam":
		msgKey = "comment_status_spam"
	case "trash":
		msgKey = "comment_status_trash"
	default:
		msgKey = "comment_untrashed"
	}

	logEvent(sh.LoggerComment, sh.LevelInfo, msgKey, []sh.Context{
		{Key: "comment_id", Value: commentID},
		{Key: "comment_post_title", Value: postTitle},
		{Key: "comment_new_status", Value: newStatus},
		{Key: "comment_old_status", Value: oldStatus},
	})
	return hs.Null(), nil
}

func deleteComment(args []hs.Value) (hs.Value, error) {
	if len(args) < 1 {
		return hs.Null(), nil
	}
	logEvent(sh.LoggerComment, sh.LevelInfo, "comment_deleted", []sh.Context{
		{Key: "comment_id", Value: fromHost(args[0])},
	})
	return hs.Null(), nil
}

func createdTerm(args []hs.Value) (hs.Value, error) {
	if len(args) < 3 {
		return hs.Null(), nil
	}
	termID := fromHost(args[0])
	taxonomy := fromHost(args[2])
	termName := hostText("get_term_field", hs.Text("name"), hs.Int(int64(atoi(termID))))
	logEvent(sh.LoggerTerm, sh.LevelInfo, "created_term", []sh.Context{
		{Key: "term_id", Value: termID}, {Key: "term_name", Value: termName}, {Key: "term_taxonomy", Value: taxonomy},
	})
	return hs.Null(), nil
}

func deletedTerm(args []hs.Value) (hs.Value, error) {
	if len(args) < 3 {
		return hs.Null(), nil
	}
	logEvent(sh.LoggerTerm, sh.LevelInfo, "deleted_term", []sh.Context{
		{Key: "term_id", Value: fromHost(args[0])}, {Key: "term_taxonomy", Value: fromHost(args[2])},
	})
	return hs.Null(), nil
}

func editedTerm(args []hs.Value) (hs.Value, error) {
	if len(args) < 3 {
		return hs.Null(), nil
	}
	termID := fromHost(args[0])
	taxonomy := fromHost(args[2])
	termName := hostText("get_term_field", hs.Text("name"), hs.Int(int64(atoi(termID))))
	logEvent(sh.LoggerTerm, sh.LevelInfo, "edited_term", []sh.Context{
		{Key: "term_id", Value: termID}, {Key: "term_name", Value: termName}, {Key: "term_taxonomy", Value: taxonomy},
	})
	return hs.Null(), nil
}

func addAttachment(args []hs.Value) (hs.Value, error) {
	if len(args) < 1 {
		return hs.Null(), nil
	}
	pid := fromHost(args[0])
	logEvent(sh.LoggerMedia, sh.LevelInfo, "attachment_created", []sh.Context{
		{Key: "post_id", Value: pid},
		{Key: "attachment_title", Value: hostText("get_post_field", hs.Text("post_title"), hs.Int(int64(atoi(pid))))},
	})
	return hs.Null(), nil
}

func deleteAttachment(args []hs.Value) (hs.Value, error) {
	if len(args) < 1 {
		return hs.Null(), nil
	}
	pid := fromHost(args[0])
	logEvent(sh.LoggerMedia, sh.LevelInfo, "attachment_deleted", []sh.Context{
		{Key: "post_id", Value: pid},
		{Key: "attachment_title", Value: hostText("get_post_field", hs.Text("post_title"), hs.Int(int64(atoi(pid))))},
	})
	return hs.Null(), nil
}

func switchTheme(args []hs.Value) (hs.Value, error) {
	if len(args) < 1 {
		return hs.Null(), nil
	}
	newTheme := fromHost(args[0])
	oldTheme := ""
	if len(args) >= 2 {
		oldTheme = fromHost(args[1])
	}
	logEvent(sh.LoggerTheme, sh.LevelInfo, "theme_switched", []sh.Context{
		{Key: "new_theme", Value: newTheme},
		{Key: "old_theme", Value: oldTheme},
	})
	return hs.Null(), nil
}

func purgeCron([]hs.Value) (hs.Value, error) {
	days := 60
	if v, ok, _ := hs.GetOption(optRetentionDays); ok {
		if n := atoi(fromHost(v)); n > 0 {
			days = n
		}
	}
	eventsTable := hs.Table(tableEvents)
	contextsTable := hs.Table(tableContexts)
	_, _, _ = hs.Query(sh.PurgeSQL(eventsTable, contextsTable), hs.Int(int64(days)))
	return hs.Null(), nil
}

// REST API

func restGetEventsPerm([]hs.Value) (hs.Value, error) {
	if hs.Can("manage_options") {
		return hs.Bool(true), nil
	}
	return hs.Bool(false), nil
}

func restGetEvents(args []hs.Value) (hs.Value, error) {
	q := sh.LogQuery{Page: 1, PerPage: 20}
	if len(args) > 0 {
		params := fromHost(args[0])
		if p := extractJSONField(params, "page"); p != "" {
			if n := atoi(p); n > 0 {
				q.Page = n
			}
		}
		if pp := extractJSONField(params, "per_page"); pp != "" {
			if n := atoi(pp); n > 0 {
				q.PerPage = n
			}
		}
		if s := extractJSONField(params, "search"); s != "" {
			q.Search = s
		}
	}
	result := queryEvents(q)
	json := sh.EventsToJSON(result.Entries, result.Total, result.TotalPages, result.Page)
	return hs.Response(200, json), nil
}

func restGetStatsSummaryPerm([]hs.Value) (hs.Value, error) {
	if hs.Can("manage_options") {
		return hs.Bool(true), nil
	}
	return hs.Bool(false), nil
}

func restGetStatsSummary([]hs.Value) (hs.Value, error) {
	result := queryEvents(sh.LogQuery{Page: 1, PerPage: 10000})

	userCount := 0
	seenUsers := map[string]bool{}
	loggerCounts := map[string]int{}
	for _, e := range result.Entries {
		if e.UserID != "" && !seenUsers[e.UserID] {
			seenUsers[e.UserID] = true
			userCount++
		}
		loggerCounts[e.Logger]++
	}

	json := `{"total":` + intStr64(int64(result.Total)) +
		`,"users":` + intStr64(int64(userCount)) +
		`,"loggers":{`
	first := true
	for logger, count := range loggerCounts {
		if !first {
			json += ","
		}
		json += sh.JSONString(logger) + ":" + intStr64(int64(count))
		first = false
	}
	json += `}}`
	return hs.Response(200, json), nil
}

func restGetSearchOptionsPerm([]hs.Value) (hs.Value, error) {
	if hs.Can("edit_posts") {
		return hs.Bool(true), nil
	}
	return hs.Bool(false), nil
}

func restGetSearchOptions([]hs.Value) (hs.Value, error) {
	loggers := []string{
		sh.LoggerPost, sh.LoggerUser, sh.LoggerPlugin, sh.LoggerTheme,
		sh.LoggerOptions, sh.LoggerComment, sh.LoggerTerm, sh.LoggerMedia, sh.LoggerSelf,
	}
	levels := []string{
		sh.LevelEmergency, sh.LevelAlert, sh.LevelCritical, sh.LevelError,
		sh.LevelWarning, sh.LevelNotice, sh.LevelInfo, sh.LevelDebug,
	}

	json := `{"loggers":[`
	for i, l := range loggers {
		if i > 0 {
			json += ","
		}
		json += sh.JSONString(l)
	}
	json += `],"levels":[`
	for i, l := range levels {
		if i > 0 {
			json += ","
		}
		json += sh.JSONString(l)
	}
	json += `]}`
	return hs.Response(200, json), nil
}

// Helpers

func loadSettings() sh.Settings {
	s := sh.DefaultSettings()
	if v, ok, _ := hs.GetOption(optShowOnDashboard); ok {
		s.ShowOnDashboard = fromHost(v) == "1"
	}
	if v, ok, _ := hs.GetOption(optShowInAdminBar); ok {
		s.ShowInAdminBar = fromHost(v) == "1"
	}
	if v, ok, _ := hs.GetOption(optMenuPageLocation); ok {
		s.MenuPageLocation = fromHost(v)
	}
	if v, ok, _ := hs.GetOption(optPagerSize); ok {
		if n := atoi(fromHost(v)); n > 0 {
			s.PagerSize = n
		}
	}
	if v, ok, _ := hs.GetOption(optPagerSizeDash); ok {
		if n := atoi(fromHost(v)); n > 0 {
			s.PagerSizeDashboard = n
		}
	}
	if v, ok, _ := hs.GetOption(optRetentionDays); ok {
		if n := atoi(fromHost(v)); n > 0 {
			s.RetentionDays = n
		}
	}
	if v, ok, _ := hs.GetOption(optEmailEnabled); ok {
		s.EmailReportEnabled = fromHost(v) == "1"
	}
	if v, ok, _ := hs.GetOption(optEmailAdmin); ok {
		s.EmailReportAdmin = fromHost(v) == "1"
	}
	if v, ok, _ := hs.GetOption(optEmailRecipients); ok {
		s.EmailReportRecipients = fromHost(v)
	}
	return s
}

func hostText(name string, args ...hs.Value) string {
	v, err := hs.Get(name, args...)
	if err != nil {
		return ""
	}
	return fromHost(v)
}

func isOwnOption(name string) bool {
	for _, o := range allOptions {
		if name == o {
			return true
		}
	}
	return false
}

func isTransientOption(name string) bool {
	if len(name) > 11 && name[:11] == "_transient_" {
		return true
	}
	if len(name) > 16 && name[:16] == "_site_transient_" {
		return true
	}
	return false
}

func trimJSON(s string) string {
	for len(s) > 0 && (s[0] == ' ' || s[0] == '\t' || s[0] == '\n' || s[0] == '\r') {
		s = s[1:]
	}
	for len(s) > 0 && (s[len(s)-1] == ' ' || s[len(s)-1] == '\t' || s[len(s)-1] == '\n' || s[len(s)-1] == '\r') {
		s = s[:len(s)-1]
	}
	return s
}

func extractJSONField(json, field string) string {
	key := `"` + field + `"`
	idx := 0
	for idx < len(json) {
		pos := indexOf(json[idx:], key)
		if pos < 0 {
			return ""
		}
		idx += pos + len(key)
		for idx < len(json) && (json[idx] == ' ' || json[idx] == ':' || json[idx] == '\t') {
			idx++
		}
		if idx >= len(json) {
			return ""
		}
		if json[idx] == '"' {
			end := idx + 1
			for end < len(json) && json[end] != '"' {
				if json[end] == '\\' {
					end++
				}
				end++
			}
			return json[idx+1 : end]
		}
		start := idx
		for idx < len(json) && json[idx] != ',' && json[idx] != '}' && json[idx] != ' ' {
			idx++
		}
		return json[start:idx]
	}
	return ""
}

func indexOf(s, sub string) int {
	if len(sub) > len(s) {
		return -1
	}
	for i := 0; i <= len(s)-len(sub); i++ {
		if s[i:i+len(sub)] == sub {
			return i
		}
	}
	return -1
}

// adminEnqueue registers and enqueues styles/scripts on Simple History pages.
func adminEnqueue(args []hs.Value) (hs.Value, error) {
	hookSuffix := ""
	if len(args) > 0 {
		hookSuffix = fromHost(args[0])
	}

	// Only enqueue on our own pages
	if !isOurPage(hookSuffix) {
		return hs.Null(), nil
	}

	version := "5.39.1"

	steps := []func() error{
		func() error { return hs.RegisterStyle("simple_history_variables", "css/variables.css", nil, version) },
		func() error { return hs.EnqueueStyle("simple_history_variables") },
		func() error {
			return hs.RegisterStyle("simple_history_styles", "css/styles.css", []string{"simple_history_variables"}, version)
		},
		func() error { return hs.EnqueueStyle("simple_history_styles") },
		func() error { return hs.RegisterStyle("simple_history_icons", "css/icons.css", nil, version) },
		func() error { return hs.EnqueueStyle("simple_history_icons") },
		func() error {
			return hs.RegisterStyle("simple_history_utility_styles", "css/utility-classes.css", nil, version)
		},
		func() error { return hs.EnqueueStyle("simple_history_utility_styles") },
	}

	// Sidebar CSS on event log page
	if indexOf(hookSuffix, menuPageSlug) >= 0 {
		steps = append(steps,
			func() error {
				return hs.RegisterStyle("simple-history-insights-sidebar", "css/simple-history-insights-sidebar.css", nil, version)
			},
			func() error { return hs.EnqueueStyle("simple-history-insights-sidebar") },
			func() error {
				return hs.RegisterScript("simple_history_chart_js", "js/chart.4.4.8.min.js", []string{"jquery"}, version, true)
			},
			func() error { return hs.EnqueueScript("simple_history_chart_js") },
			func() error {
				return hs.RegisterScript("simple-history-insights-sidebar", "js/simple-history-insights-sidebar.js",
					[]string{"jquery", "simple_history_chart_js"}, version, true)
			},
			func() error { return hs.EnqueueScript("simple-history-insights-sidebar") },
		)
	}

	// Stats page CSS/JS
	if indexOf(hookSuffix, statsPageSlug) >= 0 {
		steps = append(steps,
			func() error {
				return hs.RegisterStyle("simple-history-stats", "css/simple-history-stats.css", nil, version)
			},
			func() error { return hs.EnqueueStyle("simple-history-stats") },
			func() error {
				return hs.RegisterScript("simple_history_chart_js", "js/chart.4.4.8.min.js", []string{"jquery"}, version, true)
			},
			func() error { return hs.EnqueueScript("simple_history_chart_js") },
			func() error {
				return hs.RegisterScript("simple-history-stats-js", "js/simple-history-stats.js", nil, version, true)
			},
			func() error { return hs.EnqueueScript("simple-history-stats-js") },
		)
	}

	// jQuery scripts.js on all our pages
	steps = append(steps,
		func() error {
			return hs.RegisterScript("simple_history_script", "js/scripts.js", []string{"jquery"}, version, true)
		},
		func() error { return hs.EnqueueScript("simple_history_script") },
	)

	// Silently ignore errors: the host may not serve assets.Register yet
	// (v0.2.17 returns "not served by this host yet"). The inline CSS in
	// pageCSS() provides a fallback. When a future runtime serves assets
	// the enqueued originals will layer on top.
	for _, step := range steps {
		_ = step()
	}
	return hs.Null(), nil
}

func isOurPage(hookSuffix string) bool {
	slugs := []string{menuPageSlug, settingsPageSlug, statsPageSlug, toolsPageSlug, helpPageSlug, promoPageSlug}
	for _, s := range slugs {
		if indexOf(hookSuffix, s) >= 0 {
			return true
		}
	}
	return false
}

// Submenu page callbacks

func statsPage([]hs.Value) (hs.Value, error) {
	retDays := 60
	if v, ok, _ := hs.GetOption(optRetentionDays); ok {
		if n := atoi(fromHost(v)); n > 0 {
			retDays = n
		}
	}

	result := queryEvents(sh.LogQuery{Page: 1, PerPage: 1000})
	settingsURL, _ := hs.Get("admin_url", hs.Text("admin.php?page="+settingsPageSlug))
	html := sh.StatsPage(result.Entries, result.Total, fromHost(settingsURL), retDays, menuPageSlug)
	return hs.Text(html), nil
}

func toolsPage([]hs.Value) (hs.Value, error) {
	settingsURL, _ := hs.Get("admin_url", hs.Text("admin.php?page="+settingsPageSlug))
	retDays := 60
	if v, ok, _ := hs.GetOption(optRetentionDays); ok {
		if n := atoi(fromHost(v)); n > 0 {
			retDays = n
		}
	}
	html := sh.ToolsPage(fromHost(settingsURL), retDays, menuPageSlug)
	return hs.Text(html), nil
}

func helpPage([]hs.Value) (hs.Value, error) {
	settingsURL, _ := hs.Get("admin_url", hs.Text("admin.php?page="+settingsPageSlug))
	retDays := 60
	if v, ok, _ := hs.GetOption(optRetentionDays); ok {
		if n := atoi(fromHost(v)); n > 0 {
			retDays = n
		}
	}
	html := sh.HelpPage(fromHost(settingsURL), retDays, menuPageSlug)
	return hs.Text(html), nil
}

func promoPage([]hs.Value) (hs.Value, error) {
	settingsURL, _ := hs.Get("admin_url", hs.Text("admin.php?page="+settingsPageSlug))
	retDays := 60
	if v, ok, _ := hs.GetOption(optRetentionDays); ok {
		if n := atoi(fromHost(v)); n > 0 {
			retDays = n
		}
	}
	html := sh.PromoPage(fromHost(settingsURL), retDays, menuPageSlug)
	return hs.Text(html), nil
}

func extractQueryParam(uri, param string) string {
	key := param + "="
	idx := indexOf(uri, key)
	if idx < 0 {
		return ""
	}
	start := idx + len(key)
	end := start
	for end < len(uri) && uri[end] != '&' && uri[end] != '#' {
		end++
	}
	return uri[start:end]
}
