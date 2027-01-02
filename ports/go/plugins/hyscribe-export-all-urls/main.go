// SPDX-License-Identifier: AGPL-3.0-or-later

// HyScribe Export All URLs: Export All URLs 6.0's export page, snapshots,
// CSV/JSON downloads, and settings link. The plugin's own logic is in
// package sh; this file wires it to the host.
package main

import (
	"hyscribe-export-all-urls/hs"
	"hyscribe-export-all-urls/sh"
)

const (
	pageSlug       = "extract-all-urls-settings"
	optDBVersion   = "eau_db_version"
	dbVersion      = "1"
	tableSnapshots = "eau_snapshots"
	tableItems     = "eau_snapshot_items"
	exportNonce    = "export_urls"
	snapshotNonce  = "eau_snapshot"
)

// Callback numbers.
const (
	cbExportPage uint32 = iota
	cbLoadExportPage
	cbSettingsLink
	cbAdminEnqueue
)

func main() {}

func init() {
	p := hs.Plugin{
		Init:      register,
		Activate:  activate,
		Upgrade:   upgrade,
		Uninstall: uninstall,
		Callbacks: []hs.Callback{
			cbExportPage:     exportPage,
			cbLoadExportPage: loadExportPage,
			cbSettingsLink:   settingsLink,
			cbAdminEnqueue:   adminEnqueue,
		},
	}
	hs.Export(p)
}

func register() error {
	steps := []func() error{
		// Admin page under Tools
		func() error {
			return hs.AddMenuPage("tools.php", "Export All URLs", "Export All URLs",
				"manage_options", pageSlug, cbExportPage, "")
		},
		// Load action for the page
		func() error {
			return hs.AddAction("load-tools_page_"+pageSlug, cbLoadExportPage, 10, 0)
		},
		// Enqueue scripts on our pages
		func() error {
			return hs.AddAction("admin_enqueue_scripts", cbAdminEnqueue, 10, 1)
		},
		// Plugin action links
		func() error {
			return hs.AddFilter("plugin_action_links_export-all-urls/extract-all-urls.php",
				cbSettingsLink, 10, 1)
		},
	}

	for _, step := range steps {
		if err := step(); err != nil {
			return err
		}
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
	snapTable := hs.Table(tableSnapshots)
	itemsTable := hs.Table(tableItems)
	_ = hs.DropTable(itemsTable)
	_ = hs.DropTable(snapTable)
	_ = hs.DeleteOption(optDBVersion)
	return nil
}

func createTables() error {
	snapTable := hs.Table(tableSnapshots)
	itemsTable := hs.Table(tableItems)
	cc := hs.CharsetCollate()

	if err := hs.DBDelta(sh.CreateSnapshotsSQL(snapTable, cc)); err != nil {
		return err
	}
	if err := hs.DBDelta(sh.CreateSnapshotItemsSQL(itemsTable, cc)); err != nil {
		return err
	}
	_ = hs.UpdateOption(optDBVersion, hs.Text(dbVersion))
	return nil
}

// Page callbacks

func loadExportPage(args []hs.Value) (hs.Value, error) {
	// Handle form submissions (Display Here, Take Snapshot, etc.)
	raw := hs.PostJSON()
	if raw == "" || raw == "{}" {
		return hs.Null(), nil
	}

	action := extractJSONField(raw, "action")

	// Handle snapshot actions
	switch action {
	case "eau_take_snapshot":
		if !hs.Can("manage_options") {
			return hs.Null(), nil
		}
		nonce := extractJSONField(raw, "_wpnonce")
		if !hs.VerifyNonce(nonce, snapshotNonce) {
			return hs.Null(), hs.WPDie("The link you followed has expired.", "Something went wrong.", 403)
		}
		// Create snapshot (simplified: stores current time as label)
		label := extractJSONField(raw, "snapshot-label")
		snapTable := hs.Table(tableSnapshots)
		now := hs.CurrentTimeMySQL()
		_, _, _ = hs.Query(sh.InsertSnapshotSQL(snapTable),
			hs.Text(now), hs.Text(label), hs.Int(0), hs.Text("1"))
		return hs.Null(), nil

	case "eau_delete_snapshot":
		if !hs.Can("manage_options") {
			return hs.Null(), nil
		}
		nonce := extractJSONField(raw, "_wpnonce")
		if !hs.VerifyNonce(nonce, snapshotNonce) {
			return hs.Null(), hs.WPDie("The link you followed has expired.", "Something went wrong.", 403)
		}
		id := extractJSONField(raw, "id")
		if id != "" {
			itemsTable := hs.Table(tableItems)
			snapTable := hs.Table(tableSnapshots)
			_, _, _ = hs.Query(sh.DeleteSnapshotItemsSQL(itemsTable), hs.Int(int64(atoi(id))))
			_, _, _ = hs.Query(sh.DeleteSnapshotSQL(snapTable), hs.Int(int64(atoi(id))))
		}
		return hs.Null(), nil
	}

	return hs.Null(), nil
}

func exportPage([]hs.Value) (hs.Value, error) {
	if !hs.Can("manage_options") {
		return hs.Text("<p>You do not have sufficient permissions.</p>"), nil
	}

	uri := hs.Server("REQUEST_URI")
	tab := extractQueryParam(uri, "tab")
	msg := extractQueryParam(uri, "eau_msg")

	if tab == "snapshots" {
		return hs.Text(renderSnapshotsPage(msg)), nil
	}

	return hs.Text(renderExportPage()), nil
}

func renderExportPage() string {
	// Build post types list
	postTypes := []sh.PostTypeOption{
		{Value: "any", Label: "All Types (pages, posts, and custom post types)"},
		{Value: "page", Label: "Pages"},
		{Value: "post", Label: "Posts"},
	}

	// Build status list
	statuses := []sh.StatusOption{
		{Value: "publish", Label: "Published"},
		{Value: "pending", Label: "Pending"},
		{Value: "draft", Label: "Draft & Auto Draft"},
		{Value: "future", Label: "Future Scheduled"},
		{Value: "private", Label: "Private"},
		{Value: "trash", Label: "Trashed"},
		{Value: "all", Label: "All (Published, Pending, Draft, Future Scheduled, Private & Trash)"},
	}

	// Build users list
	users := []sh.UserOption{
		{Value: "all", Label: "All"},
	}

	nonceFields := ""
	nf := hs.CreateNonce(exportNonce)
	nonceFields = `<input type="hidden" name="_wpnonce" value="` + sh.EscAttr(nf) + `">`

	// Default CSV name
	csvName := "export-all-urls"

	d := sh.ExportPageData{
		PostTypes:      postTypes,
		Statuses:       statuses,
		Users:          users,
		SelectedType:   "any",
		SelectedFields: []string{"url", "title"},
		SelectedStatus: []string{"publish"},
		SelectedUser:   "all",
		SelectedFormat: "text",
		CSVName:        csvName,
		PageSlug:       pageSlug,
		NonceFields:    nonceFields,
	}

	return sh.ExportPage(d)
}

func renderSnapshotsPage(msg string) string {
	snapTable := hs.Table(tableSnapshots)
	rows, _, _ := hs.QueryNoArgs(sh.SelectSnapshotsSQL(snapTable))

	var snapshots []sh.Snapshot
	for _, row := range rows {
		snapshots = append(snapshots, sh.Snapshot{
			ID:          row["id"],
			CreatedAt:   row["created_at"],
			Label:       row["label"],
			PostCount:   row["post_count"],
			Fingerprint: row["fingerprint"],
		})
	}

	nf := hs.CreateNonce(snapshotNonce)
	nonceFields := `<input type="hidden" name="_wpnonce" value="` + sh.EscAttr(nf) + `">`

	return sh.SnapshotsPage(snapshots, pageSlug, nonceFields, msg)
}

func settingsLink(args []hs.Value) (hs.Value, error) {
	raw := ""
	if len(args) > 0 {
		raw = trimJSON(fromHost(args[0]))
	}
	adminURL, _ := hs.Get("admin_url", hs.Text("admin.php?page="+pageSlug))
	link := sh.JSONString(sh.SettingsLink(fromHost(adminURL)))
	if raw == "" || raw == "{}" || raw == "[]" {
		return hs.JSON(`{"export_urls":` + link + `}`), nil
	}
	if len(raw) > 1 && raw[len(raw)-1] == '}' {
		return hs.JSON(`{"export_urls":` + link + `,` + raw[1:]), nil
	}
	if len(raw) > 1 && raw[len(raw)-1] == ']' {
		return hs.JSON(`[` + link + `,` + raw[1:]), nil
	}
	return hs.JSON(`{"export_urls":` + link + `}`), nil
}

func adminEnqueue(args []hs.Value) (hs.Value, error) {
	hookSuffix := ""
	if len(args) > 0 {
		hookSuffix = fromHost(args[0])
	}
	if indexOf(hookSuffix, pageSlug) < 0 {
		return hs.Null(), nil
	}

	version := "6.0"
	steps := []func() error{
		func() error {
			return hs.RegisterStyle("eau-style", "assets/css/style.css", nil, version)
		},
		func() error { return hs.EnqueueStyle("eau-style") },
		func() error {
			return hs.RegisterScript("eau-script", "assets/js/script.js", []string{"jquery"}, version, true)
		},
		func() error { return hs.EnqueueScript("eau-script") },
	}
	for _, step := range steps {
		_ = step()
	}
	return hs.Null(), nil
}

// Helpers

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
		return intStr64(int64(v.F2))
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
