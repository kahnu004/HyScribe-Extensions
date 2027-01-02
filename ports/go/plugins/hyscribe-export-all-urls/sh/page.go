// SPDX-License-Identifier: AGPL-3.0-or-later

package sh

// PostTypeOption is a post type radio option.
type PostTypeOption struct {
	Value string
	Label string
}

// StatusOption is a post status checkbox option.
type StatusOption struct {
	Value string
	Label string
}

// UserOption is an author radio option.
type UserOption struct {
	Value string
	Label string
}

// ExportPageData holds everything the export tab template needs.
type ExportPageData struct {
	PostTypes      []PostTypeOption
	Statuses       []StatusOption
	Users          []UserOption
	SelectedType   string
	SelectedFields []string
	SelectedStatus []string
	SelectedUser   string
	SelectedFormat string
	PostsFrom      string
	PostsUpto      string
	ExcludeDomain  bool
	NumberOfPosts  string
	StartingPoint  string
	EndingPoint    string
	CSVName        string
	PageSlug       string
	NonceFields    string
}

// pageCSS returns inline CSS fallback.
func pageCSS() string {
	return `<style>
.eauWrapper{display:flex;flex-wrap:wrap;overflow:visible}
#eauMainContainer{width:75%;margin-bottom:0}
#eauSideContainer{width:24%;display:block}
#eauSideContainer .postbox:first-child{margin-left:20px}
.eaucolumns{float:left;display:flex;margin-top:5px}
#eauSideContainer .postbox{margin-bottom:0;float:none;position:sticky;top:32px}
#eauSideContainer .inside{margin-bottom:0}
#eauSideContainer hr{width:70%;margin:30px auto}
#eauSideContainer h3{cursor:default;text-align:center;font-size:16px}
#eauSideContainer li{list-style:disclosure-closed;margin-left:25px}
#eauDevelopedBy{text-align:center}
#outputData{border-collapse:collapse;width:98%}
#outputData tr:nth-child(even){background-color:#fff}
#outputData tr:hover{background-color:#ddd}
#outputData th{background-color:#000;color:#fff;font-weight:bold}
#outputData td,#outputData th{text-align:left;padding:8px}
#outputData th:first-child{width:4%}
#eauMainContainer code{font-size:11px;background-color:#eee;padding-left:5px;padding-right:5px}
.eau-presets{margin-bottom:12px}
.eau-presets-label{font-weight:600;margin-right:6px}
.eau-presets .eau-preset{margin-right:4px}
.eau-field-group{border:1px solid #dcdcde;border-radius:4px;margin-bottom:8px;background:#fff}
.eau-field-group>summary{cursor:pointer;padding:8px 12px;font-weight:600;list-style:none;background:#f6f7f7;border-radius:4px}
.eau-field-group[open]>summary{border-bottom:1px solid #dcdcde;border-radius:4px 4px 0 0}
.eau-field-group>summary::-webkit-details-marker{display:none}
.eau-field-group>summary::before{content:"\\25B8";display:inline-block;margin-right:8px;color:#646970}
.eau-field-group[open]>summary::before{content:"\\25BE"}
.eau-group-tools{padding:8px 12px 0;font-size:12px}
.eau-field-grid{display:grid;grid-template-columns:repeat(auto-fill,minmax(180px,1fr));gap:4px 16px;padding:8px 12px 12px}
.eau-field-grid label{display:block;white-space:nowrap}
.eau-results-toolbar{margin:0 20px 12px 0;text-align:right}
.eau-results-toolbar .eau-perpage-label{font-weight:600}
.eau-pagination{margin:14px 0;text-align:center}
.eau-pagination .eau-page-indicator{margin:0 12px;font-weight:600;vertical-align:middle}
.eau-page-title{text-align:center;font-size:28px;font-weight:700;margin:12px 0 10px;color:#1d2327}
.eau-tab-nav{margin-bottom:1em}
.eau-snapshot-take,.eau-compare-form{background:#fff;border:1px solid #dcdcde;border-radius:4px;padding:12px 16px;margin:12px 0 20px}
.eau-snapshot-take .eau-take-label{font-weight:600;margin-right:8px}
.eau-diff-summary{display:flex;gap:12px;flex-wrap:wrap;margin:12px 0 18px}
.eau-card{flex:1;min-width:120px;border-radius:6px;padding:12px 16px;display:flex;flex-direction:column}
.eau-card-label{font-size:13px}
.eau-card-num{font-size:24px;font-weight:600}
.eau-card-added{background:#edfaef}
.eau-card-added .eau-card-label,.eau-card-added .eau-card-num{color:#1a7f37}
.eau-card-removed{background:#fcebea}
.eau-card-removed .eau-card-label,.eau-card-removed .eau-card-num{color:#b32d2e}
.eau-card-modified{background:#fef8e7}
.eau-card-modified .eau-card-label,.eau-card-modified .eau-card-num{color:#8a6d1b}
.eau-card-suspicious{background:#fef8e7}
.eau-card-suspicious .eau-card-label,.eau-card-suspicious .eau-card-num{color:#8a6d1b}
.eau-badge{display:inline-block;font-size:12px;padding:1px 8px;border-radius:3px;margin:1px 2px 1px 0;white-space:nowrap}
.eau-badge-new{background:#edfaef;color:#1a7f37}
.eau-badge-removed,.eau-badge-danger{background:#fcebea;color:#b32d2e}
.eau-badge-neutral{background:#f0f0f1;color:#50575e}
.eau-badge-warn{background:#fef8e7;color:#8a6d1b}
.eau-suspicious td{background:#fef8e7!important}
.eau-diff-download{margin-top:12px}
</style>`
}

// tabNav renders the Export / Snapshots tab navigation.
func tabNav(pageSlug, activeTab string) string {
	baseURL := "admin.php?page=" + pageSlug
	exportActive := ""
	snapshotsActive := ""
	if activeTab == "snapshots" {
		snapshotsActive = " nav-tab-active"
	} else {
		exportActive = " nav-tab-active"
	}
	html := `<h1 class="eau-page-title">Export All URLs</h1>`
	html += `<nav class="nav-tab-wrapper eau-tab-nav">`
	html += `<a href="` + EscAttr(baseURL) + `" class="nav-tab` + exportActive + `">Export</a>`
	html += `<a href="` + EscAttr(baseURL+"&tab=snapshots") + `" class="nav-tab` + snapshotsActive + `">Snapshots</a>`
	html += `</nav>`
	return html
}

// ExportPage renders the full Export tab HTML.
func ExportPage(d ExportPageData) string {
	html := pageCSS()
	html += `<div class="wrap">`
	html += tabNav(d.PageSlug, "export")
	html += `<h2 align="center"><strong>Export Data from your Site</strong></h2>`
	html += `<div class="eauWrapper">`
	html += `<div id="eauMainContainer" class="postbox eaucolumns"><div class="inside">`
	html += `<form id="infoForm" method="post" action="">`
	html += `<table class="form-table">`

	// Post type radio
	html += `<tr><th>Select a Post Type to Extract Data:</th><td>`
	for _, pt := range d.PostTypes {
		chk := ""
		if pt.Value == d.SelectedType {
			chk = ` checked="checked"`
		}
		html += `<label><input type="radio" name="post-type" value="` + EscAttr(pt.Value) + `" required="required"` + chk + `> ` + EscHTML(pt.Label) + `</label><br />`
	}
	html += `</td></tr>`

	// Export fields with groups and presets
	html += `<tr><th>Export Fields:</th><td>`
	html += `<div class="eau-presets"><span class="eau-presets-label">Presets:</span>`
	for _, p := range Presets() {
		keys := ""
		for i, k := range p.Fields {
			if i > 0 {
				keys += ","
			}
			keys += k
		}
		html += `<button type="button" class="button button-secondary eau-preset" data-eau-preset="` + EscAttr(keys) + `">` + EscHTML(p.Label) + `</button>`
	}
	html += `</div>`

	groups := Groups()
	byGroup := FieldsByGroup()
	for _, g := range groups {
		fields := byGroup[g.Key]
		if len(fields) == 0 {
			continue
		}
		hasSelected := false
		for _, f := range fields {
			if contains(d.SelectedFields, f.Key) {
				hasSelected = true
				break
			}
		}
		open := !g.Collapsed || hasSelected
		openAttr := ""
		if open {
			openAttr = " open"
		}
		html += `<details class="eau-field-group"` + openAttr + `>`
		html += `<summary>` + EscHTML(g.Label) + `</summary>`
		if g.Description != "" {
			html += `<p class="description eau-group-description">` + EscHTML(g.Description) + `</p>`
		}
		html += `<div class="eau-group-tools"><a href="#" class="eau-group-all" data-eau-group="` + EscAttr(g.Key) + `">Select all</a> &nbsp;|&nbsp; <a href="#" class="eau-group-none" data-eau-group="` + EscAttr(g.Key) + `">None</a></div>`
		html += `<div class="eau-field-grid">`
		for _, f := range fields {
			chk := ""
			if contains(d.SelectedFields, f.Key) {
				chk = ` checked="checked"`
			}
			html += `<label><input type="checkbox" name="export_fields[]" value="` + EscAttr(f.Key) + `" data-eau-group="` + EscAttr(g.Key) + `"` + chk + `> ` + EscHTML(f.Label) + `</label>`
		}
		html += `</div></details>`
	}
	html += `</td></tr>`

	// Post status checkboxes
	html += `<tr><th>Post Status:</th><td>`
	for _, s := range d.Statuses {
		chk := ""
		if contains(d.SelectedStatus, s.Value) {
			chk = ` checked="checked"`
		}
		html += `<label><input type="checkbox" name="post-status[]" value="` + EscAttr(s.Value) + `"` + chk + `> ` + EscHTML(s.Label) + `</label><br />`
	}
	html += `</td></tr>`

	// Filter options toggle
	showFilters := d.PostsFrom != "" || d.PostsUpto != "" || (d.SelectedUser != "all" && d.SelectedUser != "")
	filterDisplay := "none"
	filterLabel := "Show Filter Options"
	filterOnclick := "moreFilterOptions()"
	if showFilters {
		filterDisplay = "table-row"
		filterLabel = "Hide Filter Options"
		filterOnclick = "lessFilterOptions()"
	}
	html += `<tr><th></th><td><a href="#" id="moreFilterOptionsLabel" onclick="` + EscAttr(filterOnclick) + `; return false;">` + EscHTML(filterLabel) + `</a></td></tr>`

	// Date range
	html += `<tr class="filter-options" style="display:` + filterDisplay + `"><th>Date Range:</th><td>`
	html += `<label>From:<input type="date" id="posts-from" name="posts-from" value="` + EscAttr(d.PostsFrom) + `" onmouseleave="setMinValueForPostsUptoField()" onfocusout="setMinValueForPostsUptoField()" /></label>`
	html += ` <label>To:<input type="date" id="posts-upto" name="posts-upto" value="` + EscAttr(d.PostsUpto) + `" /></label><br />`
	html += `</td></tr>`

	// Author filter
	html += `<tr class="filter-options" style="display:` + filterDisplay + `"><th>By Author:</th><td>`
	for _, u := range d.Users {
		chk := ""
		if u.Value == d.SelectedUser {
			chk = ` checked="checked"`
		}
		html += `<label><input type="radio" name="post-author" value="` + EscAttr(u.Value) + `" required="required"` + chk + `> ` + EscHTML(u.Label) + `</label><br />`
	}
	html += `</td></tr>`

	// Advanced options toggle
	showAdvanced := d.ExcludeDomain || d.NumberOfPosts == "range"
	advancedDisplay := "none"
	advancedLabel := "Show Advanced Options"
	advancedOnclick := "showAdvanceOptions()"
	if showAdvanced {
		advancedDisplay = "table-row"
		advancedLabel = "Hide Advanced Options"
		advancedOnclick = "hideAdvanceOptions()"
	}
	html += `<tr><th></th><td><a href="#" id="advanceOptionsLabel" onclick="` + EscAttr(advancedOnclick) + `; return false;">` + EscHTML(advancedLabel) + `</a></td></tr>`

	// Exclude domain
	exclChk := ""
	if d.ExcludeDomain {
		exclChk = ` checked="checked"`
	}
	html += `<tr class="advance-options" style="display:` + advancedDisplay + `"><th>Exclude Domain URL:</th><td>`
	html += `<label><input type="checkbox" name="exclude-domain" value="yes"` + exclChk + ` /> Yes</label>`
	html += ` &nbsp;&nbsp;<code>Enable this option to remove the domain from URLs, e.g., 'example.com/sample-post/' becomes '/sample-post/'</code>`
	html += `</td></tr>`

	// Number of posts
	numAll := ""
	numRange := ""
	if d.NumberOfPosts == "range" {
		numRange = ` checked="checked"`
	} else {
		numAll = ` checked="checked"`
	}
	showRange := "none"
	if d.NumberOfPosts == "range" {
		showRange = "block"
	}
	html += `<tr class="advance-options" style="display:` + advancedDisplay + `"><th>Number of Posts: <a href="#" title="Specify Post Range to Extract, It is very useful in case of Memory Out Error!" onclick="return false">?</a></th><td>`
	html += `<label><input type="radio" name="number-of-posts" value="all" required="required" onclick="hideRangeFields()"` + numAll + ` /> All</label><br />`
	html += `<label><input type="radio" name="number-of-posts" value="range" required="required" onclick="showRangeFields()"` + numRange + ` /> Specify Range</label><br />`
	html += `<div id="postRange" style="display:` + showRange + `">`
	html += `From: <input type="number" name="starting-point" placeholder="0" value="` + EscAttr(d.StartingPoint) + `">`
	html += ` To: <input type="number" name="ending-point" placeholder="500" value="` + EscAttr(d.EndingPoint) + `">`
	html += `</div></td></tr>`

	// Download file name
	html += `<tr class="advance-options" style="display:` + advancedDisplay + `"><th>Download File Name:</th><td>`
	html += `<label><input type="text" name="csv-file-name" value="` + EscAttr(d.CSVName) + `" size="40" /></label>`
	html += `</td></tr>`

	// Download format
	csvChk := ""
	jsonChk := ""
	if d.SelectedFormat == "json" {
		jsonChk = ` checked="checked"`
	} else {
		csvChk = ` checked="checked"`
	}
	html += `<tr><th>Download Format:</th><td>`
	html += `<label><input type="radio" name="export-type" value="text"` + csvChk + `> CSV File</label><br />`
	html += `<label><input type="radio" name="export-type" value="json"` + jsonChk + `> JSON File</label><br />`
	html += `</td></tr>`

	// Buttons
	html += `<tr><td></td><td>`
	html += `<button type="submit" name="export" class="button button-primary" formaction="admin-post.php">Download</button>`
	html += ` <button type="submit" name="display" class="button button-secondary">Display Here</button>`
	html += `</td></tr>`

	html += `</table>`
	html += d.NonceFields
	html += `<input type="hidden" name="action" value="eau_export">`
	html += `<input type="hidden" name="form_submitted" value="1">`
	html += `</form></div></div>`

	// Sidebar
	html += sidebarExport()
	html += `</div></div>`
	return html
}

func sidebarExport() string {
	html := `<div id="eauSideContainer" class="eaucolumns"><div class="postbox"><h3>Want to Support?</h3><div class="inside">`
	html += `<p>If you enjoyed the plugin, and want to support:</p>`
	html += `<ul><li><a href="https://AtlasGondal.com/contact-me/?utm_source=self&utm_medium=wp&utm_campaign=export-all-urls&utm_term=hire-me" target="_blank">Hire me</a> on a project</li></ul>`
	html += `<hr><h3>Wanna say Thanks?</h3>`
	html += `<ul><li>Leave <a href="https://wordpress.org/support/plugin/export-all-urls/reviews/?filter=5#new-post" target="_blank">&#9733;&#9733;&#9733;&#9733;&#9733;</a> rating</li></ul>`
	html += `<hr><h3>Got a Problem?</h3>`
	html += `<p>Want to report a bug or suggest a feature? You can:</p>`
	html += `<ul><li>Create <a href="https://wordpress.org/support/plugin/export-all-urls/" target="_blank">Support Ticket</a></li></ul>`
	html += `<hr><h4 id="eauDevelopedBy">Developed by: <a href="https://AtlasGondal.com/?utm_source=self&utm_medium=wp&utm_campaign=export-all-urls&utm_term=developed-by" target="_blank">Atlas Gondal</a></h4>`
	html += `</div></div></div>`
	return html
}

// RenderHTMLTable renders the on-page results table with pagination controls.
func RenderHTMLTable(labels []string, rows [][]string, total int) string {
	html := `<h1 align="center" style="padding:10px 0;"><strong>Below is a list of Exported Data:</strong></h1>`
	html += `<h2 align="center" style="font-weight:normal;">Total number of links: <strong>` + itoa(total) + `</strong>.</h2>`

	// Per-page selector
	html += `<div class="eau-results-toolbar"><label class="eau-perpage-label">Results per page: `
	html += `<select class="eau-perpage">`
	for _, size := range []string{"100", "250", "500", "750", "1000"} {
		sel := ""
		if size == "100" {
			sel = ` selected="selected"`
		}
		html += `<option value="` + size + `"` + sel + `>` + size + `</option>`
	}
	html += `<option value="all">All</option></select></label></div>`

	// Table
	html += `<table id="outputData" class="wp-list-table widefat fixed striped"><thead><tr>`
	for _, l := range labels {
		html += `<th>` + EscHTML(ucfirst(l)) + `</th>`
	}
	html += `</tr></thead><tbody>`
	counter := 1
	for _, row := range rows {
		html += `<tr><td>` + itoa(counter) + `</td>`
		for _, cell := range row {
			html += `<td>` + EscHTML(cell) + `</td>`
		}
		html += `</tr>`
		counter++
	}
	html += `</tbody></table>`

	// Pagination
	html += `<div class="eau-pagination" style="display:none">`
	html += `<button type="button" class="button eau-prev">Previous</button>`
	html += `<span class="eau-page-indicator"></span>`
	html += `<button type="button" class="button eau-next">Next</button>`
	html += `</div>`

	return html
}

// SnapshotsPage renders the Snapshots tab HTML.
func SnapshotsPage(snapshots []Snapshot, pageSlug, nonceFields, msg string) string {
	html := pageCSS()
	html += `<div class="wrap">`
	html += tabNav(pageSlug, "snapshots")

	// Status messages
	if msg == "created" {
		html += `<div class="notice notice-success is-dismissible"><p>Snapshot created.</p></div>`
	} else if msg == "deleted" {
		html += `<div class="notice notice-success is-dismissible"><p>Snapshot deleted.</p></div>`
	} else if msg == "error" {
		html += `<div class="notice notice-error is-dismissible"><p>Could not create the snapshot.</p></div>`
	}

	html += `<div class="eauWrapper"><div id="eauMainContainer" class="postbox eaucolumns"><div class="inside">`

	// Take snapshot form
	html += `<form method="post" action="admin-post.php" class="eau-snapshot-take">`
	html += `<input type="hidden" name="action" value="eau_take_snapshot">`
	html += nonceFields
	html += `<label class="eau-take-label">Take a new snapshot</label>`
	html += `<input type="text" name="snapshot-label" placeholder="Optional label, e.g. before migration" size="36" />`
	html += ` <button type="submit" class="button button-primary">Take snapshot</button>`
	html += `<p class="description">Records a fingerprint of every post and page (all types, all languages) so you can detect changes later.</p>`
	html += `</form>`

	html += `<h3>Saved snapshots</h3>`

	if len(snapshots) == 0 {
		html += `<p>No snapshots yet. Take your first snapshot above.</p>`
	} else {
		html += `<table class="wp-list-table widefat fixed striped"><thead><tr>`
		html += `<th>Date</th><th>Label</th><th style="width:80px;">Posts</th><th style="width:160px;">Actions</th>`
		html += `</tr></thead><tbody>`
		for _, s := range snapshots {
			html += `<tr>`
			html += `<td>` + EscHTML(s.CreatedAt) + `</td>`
			html += `<td>` + EscHTML(s.Label) + `</td>`
			html += `<td>` + EscHTML(s.PostCount) + `</td>`
			html += `<td><a href="admin.php?page=` + EscAttr(pageSlug) + `&tab=snapshots&cmp_from=` + EscAttr(s.ID) + `">Compare</a> | `
			html += `<a href="#" onclick="return confirm('Delete this snapshot?');">Delete</a></td>`
			html += `</tr>`
		}
		html += `</tbody></table>`

		// Compare form
		html += `<h3>Compare</h3>`
		html += `<form method="post" action="" class="eau-compare-form">`
		html += nonceFields
		html += `<label>Compare <select name="compare-from">`
		for _, s := range snapshots {
			html += `<option value="` + EscAttr(s.ID) + `">` + EscHTML(s.CreatedAt) + ` ` + EscHTML(s.Label) + `</option>`
		}
		html += `</select></label>`
		html += ` <label>with <select name="compare-to">`
		html += `<option value="live">Live site (now)</option>`
		for _, s := range snapshots {
			html += `<option value="` + EscAttr(s.ID) + `">` + EscHTML(s.CreatedAt) + ` ` + EscHTML(s.Label) + `</option>`
		}
		html += `</select></label>`
		html += ` <button type="submit" name="eau_compare" class="button button-primary">Compare</button>`
		html += ` <button type="submit" name="eau_compare_live" class="button">Latest vs live site</button>`
		html += `</form>`
	}

	html += `</div></div>`

	// Sidebar
	html += sidebarSnapshots()
	html += `</div></div>`
	return html
}

func sidebarSnapshots() string {
	html := `<div id="eauSideContainer" class="eaucolumns"><div class="postbox"><div class="inside">`
	html += `<h3>About Snapshots</h3>`
	html += `<p>A snapshot records a lightweight fingerprint of every post, page and custom post type on your site, so you can detect changes later.</p>`
	html += `<hr><h3>How to use</h3>`
	html += `<ol><li>Click "Take snapshot" to record the current state.</li>`
	html += `<li>Later, use "Latest vs live site" to see what changed since then.</li>`
	html += `<li>Review the highlighted rows; download the differences if needed.</li></ol>`
	html += `<hr><h3>Why it helps</h3>`
	html += `<ul><li>Spot unauthorized or injected posts and pages.</li>`
	html += `<li>Confirm a migration moved everything across.</li>`
	html += `<li>Keep an audit trail of content changes over time.</li></ul>`
	html += `</div></div></div>`
	return html
}

// DiffSummary renders the comparison results.
func DiffSummary(diff DiffResult) string {
	added := len(diff.Added)
	removed := len(diff.Removed)
	modified := len(diff.Modified)
	total := added + removed + modified

	html := `<hr /><h3>Result</h3>`
	html += `<div class="eau-diff-summary">`
	html += `<div class="eau-card eau-card-added"><span class="eau-card-label">Added</span><span class="eau-card-num">+` + itoa(added) + `</span></div>`
	html += `<div class="eau-card eau-card-removed"><span class="eau-card-label">Removed</span><span class="eau-card-num">&minus;` + itoa(removed) + `</span></div>`
	html += `<div class="eau-card eau-card-modified"><span class="eau-card-label">Modified</span><span class="eau-card-num">` + itoa(modified) + `</span></div>`
	html += `<div class="eau-card eau-card-suspicious"><span class="eau-card-label">Notable</span><span class="eau-card-num">` + itoa(diff.Suspicious) + `</span></div>`
	html += `</div>`

	if total == 0 {
		html += `<p>No changes detected.</p>`
		return html
	}

	html += renderDiffGroup("Added", diff.Added)
	html += renderDiffGroup("Modified", diff.Modified)
	html += renderDiffGroup("Removed", diff.Removed)

	if diff.Suspicious > 0 {
		html += `<p class="description eau-suspicious-note"><span class="dashicons dashicons-warning"></span> Highlighted rows are worth reviewing if you did not make these changes yourself: newly published pages, or a changed author or status.</p>`
	}

	return html
}

func renderDiffGroup(heading string, rows []DiffRow) string {
	if len(rows) == 0 {
		return ""
	}
	html := `<h4 class="eau-diff-heading">` + EscHTML(heading) + ` (` + itoa(len(rows)) + `)</h4>`
	html += `<table class="wp-list-table widefat striped eau-diff-table"><thead><tr>`
	html += `<th class="eau-flag-col"></th><th>Title</th><th>URL</th><th>Post Type</th><th>Author</th><th>Changed</th>`
	html += `</tr></thead><tbody>`
	for _, r := range rows {
		cls := ""
		if r.Suspicious {
			cls = ` class="eau-suspicious"`
		}
		html += `<tr` + cls + `>`
		flag := ""
		if r.Suspicious {
			flag = `<span class="dashicons dashicons-warning"></span>`
		}
		html += `<td class="eau-flag-col">` + flag + `</td>`
		html += `<td>` + EscHTML(r.Title) + `</td>`
		if r.URL != "" {
			html += `<td><a href="` + EscAttr(r.URL) + `" target="_blank" rel="noopener">` + EscHTML(r.URL) + `</a></td>`
		} else {
			html += `<td></td>`
		}
		html += `<td>` + EscHTML(r.PostType) + `</td>`
		html += `<td>` + EscHTML(r.Author) + `</td>`
		html += `<td>` + renderBadges(r) + `</td>`
		html += `</tr>`
	}
	html += `</tbody></table>`
	return html
}

func renderBadges(r DiffRow) string {
	var out string
	for _, code := range r.Changed {
		switch code {
		case "new":
			out += badge("New", "eau-badge-new")
		case "removed":
			out += badge("Removed", "eau-badge-removed")
		case "title":
			out += badge("Title", "eau-badge-neutral")
		case "slug":
			out += badge("Slug", "eau-badge-neutral")
		case "content":
			out += badge("Content", "eau-badge-neutral")
		case "taxonomy":
			out += badge("Taxonomy", "eau-badge-neutral")
		case "meta":
			out += badge("Custom fields", "eau-badge-neutral")
		case "featured_image":
			out += badge("Featured image", "eau-badge-neutral")
		case "status":
			out += badge("Status: "+ucfirst(r.PostStatus), "eau-badge-warn")
		case "author":
			out += badge("Author: "+r.Author, "eau-badge-danger")
		}
	}
	if contains(r.Flags, "published") && !contains(r.Changed, "status") {
		out += badge("Published", "eau-badge-warn")
	}
	return out
}

func badge(text, cls string) string {
	return `<span class="eau-badge ` + cls + `">` + EscHTML(text) + `</span> `
}

// SettingsLink returns the HTML for the plugin action links "View URLs" link.
func SettingsLink(url string) string {
	return `<a href="` + EscAttr(url) + `">Export URLs</a>`
}

func itoa(n int) string {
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

func ucfirst(s string) string {
	if s == "" {
		return s
	}
	if s[0] >= 'a' && s[0] <= 'z' {
		return string(s[0]-32) + s[1:]
	}
	return s
}
