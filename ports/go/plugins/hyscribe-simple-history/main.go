// SPDX-License-Identifier: AGPL-3.0-or-later

// HyScribe Simple History: Simple History 5.39.1's audit logging, its admin
// page, dashboard widget, admin bar node, REST API, settings page, and
// database purge cron. The plugin's own logic is in package sh; this file
// wires it to the host.
package main

import (
	"hyscribe-simple-history/hs"
	"hyscribe-simple-history/sh"
)

// Option names, matching the original plugin.
const (
	optShowOnDashboard = "simple_history_show_on_dashboard"
	optShowAsPage      = "simple_history_show_as_page"
	optShowInAdminBar  = "simple_history_show_in_admin_bar"
	optPagerSize       = "simple_history_pager_size"
	optPagerSizeDash   = "simple_history_pager_size_dashboard"
	optEnableRSS       = "simple_history_enable_rss_feed"
	optRSSSecret       = "simple_history_rss_secret"
	optRetentionDays   = "simple_history_retention_days"
	optDBVersion       = "simple_history_db_version"
	optInstallDate     = "simple_history_install_date_gmt"
	optTotalEvents     = "simple_history_total_logged_events_count"

	settingsGroup    = "simple_history_settings_group"
	pageSlug         = "simple_history_page"
	settingsSlug     = "simple_history_settings_page"
	cronPurgeHook    = "simple_history/maybe_purge_db"
	restNamespace    = "simple-history/v1"
	clearNonceAction = "simple_history_clear_log"

	dbVersion = "10"

	// Table names (without prefix).
	tableEvents   = "simple_history"
	tableContexts = "simple_history_contexts"
)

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
)

func main() {}

func init() {
	p := hs.Plugin{
		Init:      register,
		Activate:  activate,
		Upgrade:   upgrade,
		Uninstall: uninstall,
		Callbacks: []hs.Callback{
			cbLogPage:                 logPage,
			cbLoadLogPage:             loadLogPage,
			cbSettingsPage:            settingsPage,
			cbLoadSettingsPage:        loadSettingsPage,
			cbSanitize:                sanitize,
			cbDashboardWidget:         dashboardWidget,
			cbSettingsLink:            settingsLink,
			cbTransitionPostStatus:    transitionPostStatus,
			cbDeletePost:              deletePost,
			cbUserLogin:               userLogin,
			cbUserLogout:              userLogout,
			cbLoginFailed:             loginFailed,
			cbActivatedPlugin:         activatedPlugin,
			cbDeactivatedPlugin:       deactivatedPlugin,
			cbUpdatedOption:           updatedOption,
			cbTransitionCommentStatus: transitionCommentStatus,
			cbDeleteComment:           deleteComment,
			cbCreatedTerm:             createdTerm,
			cbDeletedTerm:             deletedTerm,
			cbEditedTerm:              editedTerm,
			cbAddAttachment:           addAttachment,
			cbDeleteAttachment:        deleteAttachment,
			cbPurgeCron:               purgeCron,
			cbRestGetEvents:           restGetEvents,
			cbRestGetEventsPerm:       restGetEventsPerm,
		},
	}
	hs.Export(p)
}

func register() error {
	steps := []func() error{
		// Admin pages
		func() error {
			return hs.AddMenuPage("", "Simple History", "Simple History", "manage_options",
				pageSlug, cbLogPage, "dashicons-backup")
		},
		func() error {
			return hs.AddMenuPage(pageSlug, "Settings", "Settings", "manage_options",
				settingsSlug, cbSettingsPage, "")
		},
		func() error { return hs.AddAction("load-toplevel_page_"+pageSlug, cbLoadLogPage, 10, 0) },
		func() error {
			return hs.AddAction("load-simple-history_page_"+settingsSlug, cbLoadSettingsPage, 10, 0)
		},

		// Settings
		func() error { return hs.RegisterSetting(settingsGroup, optShowOnDashboard, cbSanitize) },
		func() error { return hs.RegisterSetting(settingsGroup, optShowAsPage, cbSanitize) },
		func() error { return hs.RegisterSetting(settingsGroup, optShowInAdminBar, cbSanitize) },
		func() error { return hs.RegisterSetting(settingsGroup, optPagerSize, cbSanitize) },
		func() error { return hs.RegisterSetting(settingsGroup, optPagerSizeDash, cbSanitize) },
		func() error { return hs.RegisterSetting(settingsGroup, optRetentionDays, cbSanitize) },
		func() error { return hs.RegisterSetting(settingsGroup, optEnableRSS, cbSanitize) },

		// Plugin action links
		func() error {
			return hs.AddFilter("plugin_action_links_simple-history/index.php", cbSettingsLink, 10, 1)
		},

		// Post logger hooks
		func() error { return hs.AddAction("transition_post_status", cbTransitionPostStatus, 10, 3) },
		func() error { return hs.AddAction("delete_post", cbDeletePost, 10, 1) },

		// User logger hooks
		func() error { return hs.AddAction("wp_login", cbUserLogin, 10, 2) },
		func() error { return hs.AddAction("wp_logout", cbUserLogout, 10, 1) },
		func() error { return hs.AddAction("wp_login_failed", cbLoginFailed, 10, 1) },

		// Plugin logger hooks
		func() error { return hs.AddAction("activated_plugin", cbActivatedPlugin, 10, 1) },
		func() error { return hs.AddAction("deactivated_plugin", cbDeactivatedPlugin, 10, 1) },

		// Options logger hook
		func() error { return hs.AddAction("updated_option", cbUpdatedOption, 10, 3) },

		// Comment logger hooks
		func() error {
			return hs.AddAction("transition_comment_status", cbTransitionCommentStatus, 10, 3)
		},
		func() error { return hs.AddAction("delete_comment", cbDeleteComment, 10, 1) },

		// Term logger hooks
		func() error { return hs.AddAction("created_term", cbCreatedTerm, 10, 3) },
		func() error { return hs.AddAction("delete_term", cbDeletedTerm, 10, 4) },
		func() error { return hs.AddAction("edited_term", cbEditedTerm, 10, 3) },

		// Media logger hooks
		func() error { return hs.AddAction("add_attachment", cbAddAttachment, 10, 1) },
		func() error { return hs.AddAction("delete_attachment", cbDeleteAttachment, 10, 1) },

		// Purge cron
		func() error { return hs.AddAction(cronPurgeHook, cbPurgeCron, 10, 0) },

		// REST API
		func() error {
			return hs.RegisterRoute(restNamespace, "/events", []string{"GET"},
				cbRestGetEvents, cbRestGetEventsPerm,
				`{"page":{"type":"integer","default":1},"per_page":{"type":"integer","default":20},"search":{"type":"string","default":""},"loggers":{"type":"string","default":""},"log_levels":{"type":"string","default":""}}`)
		},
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

	// Remove all options
	for _, name := range []string{
		optShowOnDashboard, optShowAsPage, optShowInAdminBar,
		optPagerSize, optPagerSizeDash, optEnableRSS, optRSSSecret,
		optRetentionDays, optDBVersion, optInstallDate, optTotalEvents,
	} {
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

	// Set install date if not set
	if _, ok, _ := hs.GetOption(optInstallDate); !ok {
		_ = hs.AddOption(optInstallDate, hs.Text(hs.CurrentTimeMySQL()))
	}

	// Set defaults
	defaults := map[string]string{
		optShowOnDashboard: "1",
		optShowAsPage:      "1",
		optShowInAdminBar:  "1",
		optPagerSize:       "20",
		optPagerSizeDash:   "5",
		optRetentionDays:   "60",
		optEnableRSS:       "0",
	}
	for name, val := range defaults {
		_ = hs.AddOption(name, hs.Text(val))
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
	n := int64(f)
	return intStr64(n)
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

	// Build a unique occasionsID from the logger+message combo
	occasionsID := logger + ":" + message

	// Add user context
	userID := hs.CurrentUser()
	if userID > 0 {
		contexts = append(contexts, sh.Context{Key: "_user_id", Value: intStr64(userID)})
	}

	// Add IP address if available
	ip := hs.Server("REMOTE_ADDR")
	if ip != "" {
		// Mask last octet for privacy (as the original does)
		masked := maskIP(ip)
		contexts = append(contexts, sh.Context{Key: "_server_remote_addr", Value: masked})
	}

	// Add message key to contexts
	contexts = append(contexts, sh.Context{Key: "_message_key", Value: message})

	// Insert event
	rows, insertID, err := hs.Query(sh.InsertEventSQL(eventsTable),
		hs.Text(now), hs.Text(logger), hs.Text(level),
		hs.Text(message), hs.Text(occasionsID), hs.Text(sh.InitiatorUser))
	_ = rows
	if err != nil || insertID == 0 {
		return
	}

	// Insert contexts
	for _, ctx := range contexts {
		_, _, _ = hs.Query(sh.InsertContextSQL(contextsTable),
			hs.Int(int64(insertID)), hs.Text(ctx.Key), hs.Text(ctx.Value))
	}
}

func maskIP(ip string) string {
	// Remove the last segment for privacy (IPv4: last octet, IPv6: simplified)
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

	// Count total
	countRows, _, _ := hs.QueryNoArgs(sh.CountEventsSQL(eventsTable))
	total := 0
	if len(countRows) > 0 {
		total = atoi(countRows[0]["cnt"])
	}

	// Fetch events (simplified: no filters for now, just pagination)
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

		// Fetch contexts for this event
		ctxRows, _, _ := hs.Query(sh.SelectContextsSQL(contextsTable), hs.Int(int64(atoi(entry.ID))))
		for _, cr := range ctxRows {
			entry.Contexts = append(entry.Contexts, sh.Context{Key: cr["context_key"], Value: cr["value"]})
			if cr["context_key"] == "_user_id" {
				entry.UserID = cr["value"]
			}
			if cr["context_key"] == "_server_remote_addr" {
				entry.IPAddress = cr["value"]
			}
		}

		// Look up user info from context
		if entry.UserID != "" {
			login, _ := hs.Get("get_user_by_field", hs.Text("id"), hs.Text(entry.UserID))
			if login.F0 == hs.KindJSON || login.F0 == hs.KindText {
				entry.UserLogin = fromHost(login)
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
	// Handle clear log action
	raw := hs.PostJSON()
	if raw == "" || raw == "{}" {
		return hs.Null(), nil
	}

	// Check for clear action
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

	// Clear the log
	eventsTable := hs.Table(tableEvents)
	contextsTable := hs.Table(tableContexts)
	stmts := sh.ClearSQL(eventsTable, contextsTable)
	_, _, _ = hs.QueryNoArgs(stmts[0])
	_, _, _ = hs.QueryNoArgs(stmts[1])

	// Log the clear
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
	// Read page from GET parameters via REQUEST_URI
	uri := hs.Server("REQUEST_URI")
	if p := extractQueryParam(uri, "paged"); p != "" {
		if n := atoi(p); n > 0 {
			page = n
		}
	}

	result := queryEvents(sh.LogQuery{Page: page, PerPage: perPage})
	clearNonce := hs.CreateNonce(clearNonceAction)
	html := sh.LogPage(result.Entries, result.Total, result.Page, perPage, clearNonce)
	return hs.Text(html), nil
}

func loadSettingsPage([]hs.Value) (hs.Value, error) {
	return hs.Null(), nil
}

func settingsPage([]hs.Value) (hs.Value, error) {
	s := loadSettings()
	nonce := hs.CreateNonce(settingsGroup + "-options")
	settingsFields := hs.SettingsFields(settingsGroup)
	html := sh.SettingsPage(nonce, settingsFields, s)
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
	adminURL, _ := hs.Get("admin_url", hs.Text("admin.php?page="+pageSlug))
	link := sh.JSONString(sh.SettingsLink(fromHost(adminURL)))
	if raw == "" || raw == "{}" || raw == "[]" {
		return hs.JSON(`{"settings":` + link + `}`), nil
	}
	// Prepend (the original uses array_unshift)
	if len(raw) > 1 && raw[len(raw)-1] == '}' {
		return hs.JSON(`{"settings":` + link + `,` + raw[1:]), nil
	}
	if len(raw) > 1 && raw[len(raw)-1] == ']' {
		return hs.JSON(`[` + link + `,` + raw[1:]), nil
	}
	return hs.JSON(`{"settings":` + link + `}`), nil
}

// Logger callbacks

func transitionPostStatus(args []hs.Value) (hs.Value, error) {
	if len(args) < 3 {
		return hs.Null(), nil
	}
	newStatus := fromHost(args[0])
	oldStatus := fromHost(args[1])
	postID := fromHost(args[2])

	if newStatus == oldStatus {
		return hs.Null(), nil
	}

	// Skip auto-drafts and revisions
	if newStatus == "auto-draft" || oldStatus == "auto-draft" {
		return hs.Null(), nil
	}
	if newStatus == "inherit" {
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

	contexts := []sh.Context{
		{Key: "post_id", Value: postID},
		{Key: "post_type", Value: postType},
		{Key: "post_title", Value: postTitle},
		{Key: "post_new_status", Value: newStatus},
		{Key: "post_old_status", Value: oldStatus},
	}
	logEvent(sh.LoggerPost, sh.LevelInfo, msgKey, contexts)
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

	contexts := []sh.Context{
		{Key: "post_id", Value: postID},
		{Key: "post_type", Value: postType},
		{Key: "post_title", Value: postTitle},
	}
	logEvent(sh.LoggerPost, sh.LevelInfo, "post_deleted", contexts)
	return hs.Null(), nil
}

func userLogin(args []hs.Value) (hs.Value, error) {
	if len(args) < 1 {
		return hs.Null(), nil
	}
	userLogin := fromHost(args[0])
	contexts := []sh.Context{
		{Key: "user_login", Value: userLogin},
	}
	logEvent(sh.LoggerUser, sh.LevelInfo, "user_logged_in", contexts)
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
	username := fromHost(args[0])
	contexts := []sh.Context{
		{Key: "failed_login_username", Value: username},
	}
	logEvent(sh.LoggerUser, sh.LevelWarning, "user_unknown_login_failed", contexts)
	return hs.Null(), nil
}

func activatedPlugin(args []hs.Value) (hs.Value, error) {
	if len(args) < 1 {
		return hs.Null(), nil
	}
	pluginFile := fromHost(args[0])
	contexts := []sh.Context{
		{Key: "plugin_name", Value: pluginFile},
		{Key: "plugin_slug", Value: pluginFile},
	}
	logEvent(sh.LoggerPlugin, sh.LevelInfo, "plugin_activated", contexts)
	return hs.Null(), nil
}

func deactivatedPlugin(args []hs.Value) (hs.Value, error) {
	if len(args) < 1 {
		return hs.Null(), nil
	}
	pluginFile := fromHost(args[0])
	contexts := []sh.Context{
		{Key: "plugin_name", Value: pluginFile},
		{Key: "plugin_slug", Value: pluginFile},
	}
	logEvent(sh.LoggerPlugin, sh.LevelInfo, "plugin_deactivated", contexts)
	return hs.Null(), nil
}

func updatedOption(args []hs.Value) (hs.Value, error) {
	if len(args) < 1 {
		return hs.Null(), nil
	}
	optionName := fromHost(args[0])

	// Skip our own options and transient options
	if isOwnOption(optionName) || isTransientOption(optionName) {
		return hs.Null(), nil
	}

	contexts := []sh.Context{
		{Key: "option", Value: optionName},
	}
	logEvent(sh.LoggerOptions, sh.LevelInfo, "option_updated", contexts)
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
	commentPostID := hostText("get_comment_field", hs.Text("comment_post_ID"), hs.Int(int64(atoi(commentID))))
	if commentPostID != "" {
		postTitle = hostText("get_post_field", hs.Text("post_title"), hs.Int(int64(atoi(commentPostID))))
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

	contexts := []sh.Context{
		{Key: "comment_id", Value: commentID},
		{Key: "comment_post_title", Value: postTitle},
		{Key: "comment_new_status", Value: newStatus},
		{Key: "comment_old_status", Value: oldStatus},
	}
	logEvent(sh.LoggerComment, sh.LevelInfo, msgKey, contexts)
	return hs.Null(), nil
}

func deleteComment(args []hs.Value) (hs.Value, error) {
	if len(args) < 1 {
		return hs.Null(), nil
	}
	commentID := fromHost(args[0])
	contexts := []sh.Context{
		{Key: "comment_id", Value: commentID},
	}
	logEvent(sh.LoggerComment, sh.LevelInfo, "comment_deleted", contexts)
	return hs.Null(), nil
}

func createdTerm(args []hs.Value) (hs.Value, error) {
	if len(args) < 3 {
		return hs.Null(), nil
	}
	termID := fromHost(args[0])
	_ = fromHost(args[1]) // tt_id
	taxonomy := fromHost(args[2])

	termName := hostText("get_term_field", hs.Text("name"), hs.Int(int64(atoi(termID))))

	contexts := []sh.Context{
		{Key: "term_id", Value: termID},
		{Key: "term_name", Value: termName},
		{Key: "term_taxonomy", Value: taxonomy},
	}
	logEvent(sh.LoggerTerm, sh.LevelInfo, "created_term", contexts)
	return hs.Null(), nil
}

func deletedTerm(args []hs.Value) (hs.Value, error) {
	if len(args) < 3 {
		return hs.Null(), nil
	}
	termID := fromHost(args[0])
	_ = fromHost(args[1]) // tt_id
	taxonomy := fromHost(args[2])

	contexts := []sh.Context{
		{Key: "term_id", Value: termID},
		{Key: "term_taxonomy", Value: taxonomy},
	}
	logEvent(sh.LoggerTerm, sh.LevelInfo, "deleted_term", contexts)
	return hs.Null(), nil
}

func editedTerm(args []hs.Value) (hs.Value, error) {
	if len(args) < 3 {
		return hs.Null(), nil
	}
	termID := fromHost(args[0])
	_ = fromHost(args[1]) // tt_id
	taxonomy := fromHost(args[2])

	termName := hostText("get_term_field", hs.Text("name"), hs.Int(int64(atoi(termID))))

	contexts := []sh.Context{
		{Key: "term_id", Value: termID},
		{Key: "term_name", Value: termName},
		{Key: "term_taxonomy", Value: taxonomy},
	}
	logEvent(sh.LoggerTerm, sh.LevelInfo, "edited_term", contexts)
	return hs.Null(), nil
}

func addAttachment(args []hs.Value) (hs.Value, error) {
	if len(args) < 1 {
		return hs.Null(), nil
	}
	postID := fromHost(args[0])
	title := hostText("get_post_field", hs.Text("post_title"), hs.Int(int64(atoi(postID))))

	contexts := []sh.Context{
		{Key: "post_id", Value: postID},
		{Key: "attachment_title", Value: title},
	}
	logEvent(sh.LoggerMedia, sh.LevelInfo, "attachment_created", contexts)
	return hs.Null(), nil
}

func deleteAttachment(args []hs.Value) (hs.Value, error) {
	if len(args) < 1 {
		return hs.Null(), nil
	}
	postID := fromHost(args[0])
	title := hostText("get_post_field", hs.Text("post_title"), hs.Int(int64(atoi(postID))))

	contexts := []sh.Context{
		{Key: "post_id", Value: postID},
		{Key: "attachment_title", Value: title},
	}
	logEvent(sh.LoggerMedia, sh.LevelInfo, "attachment_deleted", contexts)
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

// Helpers

func loadSettings() sh.Settings {
	s := sh.DefaultSettings()
	if v, ok, _ := hs.GetOption(optShowOnDashboard); ok {
		s.ShowOnDashboard = fromHost(v) == "1"
	}
	if v, ok, _ := hs.GetOption(optShowAsPage); ok {
		s.ShowAsPage = fromHost(v) == "1"
	}
	if v, ok, _ := hs.GetOption(optShowInAdminBar); ok {
		s.ShowInAdminBar = fromHost(v) == "1"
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
	if v, ok, _ := hs.GetOption(optEnableRSS); ok {
		s.EnableRSSFeed = fromHost(v) == "1"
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
	switch name {
	case optShowOnDashboard, optShowAsPage, optShowInAdminBar,
		optPagerSize, optPagerSizeDash, optEnableRSS, optRSSSecret,
		optRetentionDays, optDBVersion, optInstallDate, optTotalEvents:
		return true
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

// extractJSONField extracts a string value from a simple JSON object.
// This is a minimal parser; it does not handle nested objects or arrays.
func extractJSONField(json, field string) string {
	key := `"` + field + `"`
	idx := 0
	for idx < len(json) {
		pos := indexOf(json[idx:], key)
		if pos < 0 {
			return ""
		}
		idx += pos + len(key)
		// Skip whitespace and colon
		for idx < len(json) && (json[idx] == ' ' || json[idx] == ':' || json[idx] == '\t') {
			idx++
		}
		if idx >= len(json) {
			return ""
		}
		if json[idx] == '"' {
			// String value
			end := idx + 1
			for end < len(json) && json[end] != '"' {
				if json[end] == '\\' {
					end++
				}
				end++
			}
			return json[idx+1 : end]
		}
		// Number value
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
