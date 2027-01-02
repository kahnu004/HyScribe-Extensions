// SPDX-License-Identifier: AGPL-3.0-or-later

package sh

import (
	"strings"
	"testing"
)

func TestExportPage(t *testing.T) {
	d := ExportPageData{
		PostTypes:      []PostTypeOption{{Value: "any", Label: "All Types"}},
		Statuses:       []StatusOption{{Value: "publish", Label: "Published"}},
		Users:          []UserOption{{Value: "all", Label: "All"}},
		SelectedType:   "any",
		SelectedFields: []string{"title", "url"},
		SelectedStatus: []string{"publish"},
		SelectedUser:   "all",
		SelectedFormat: "text",
		CSVName:        "test-export",
		PageSlug:       "extract-all-urls-settings",
		NonceFields:    `<input type="hidden" name="_wpnonce" value="abc">`,
	}
	html := ExportPage(d)
	if !strings.Contains(html, "Export All URLs") {
		t.Fatal("expected page title")
	}
	if !strings.Contains(html, "Export Data from your Site") {
		t.Fatal("expected heading")
	}
	if !strings.Contains(html, "All Types") {
		t.Fatal("expected post type option")
	}
	if !strings.Contains(html, "Download") {
		t.Fatal("expected download button")
	}
	if !strings.Contains(html, "Display Here") {
		t.Fatal("expected display button")
	}
	if !strings.Contains(html, "eau-field-group") {
		t.Fatal("expected field groups")
	}
	if !strings.Contains(html, "SEO basics") {
		t.Fatal("expected preset button")
	}
}

func TestExportPage_Tabs(t *testing.T) {
	d := ExportPageData{
		PageSlug:       "extract-all-urls-settings",
		SelectedFields: []string{"url"},
		SelectedStatus: []string{"publish"},
		SelectedUser:   "all",
		SelectedFormat: "text",
		SelectedType:   "any",
	}
	html := ExportPage(d)
	if !strings.Contains(html, "nav-tab-active") {
		t.Fatal("expected active tab")
	}
	if !strings.Contains(html, "Export") {
		t.Fatal("expected Export tab")
	}
	if !strings.Contains(html, "Snapshots") {
		t.Fatal("expected Snapshots tab")
	}
}

func TestSnapshotsPage_Empty(t *testing.T) {
	html := SnapshotsPage(nil, "extract-all-urls-settings", "<nonce>", "")
	if !strings.Contains(html, "No snapshots yet") {
		t.Fatal("expected empty state message")
	}
	if !strings.Contains(html, "Take snapshot") {
		t.Fatal("expected take snapshot button")
	}
}

func TestSnapshotsPage_WithSnapshots(t *testing.T) {
	snaps := []Snapshot{
		{ID: "1", CreatedAt: "2027-01-01 12:00:00", Label: "initial", PostCount: "42", Fingerprint: "1"},
	}
	html := SnapshotsPage(snaps, "extract-all-urls-settings", "<nonce>", "created")
	if !strings.Contains(html, "Snapshot created.") {
		t.Fatal("expected success message")
	}
	if !strings.Contains(html, "initial") {
		t.Fatal("expected snapshot label")
	}
	if !strings.Contains(html, "42") {
		t.Fatal("expected post count")
	}
	if !strings.Contains(html, "Compare") {
		t.Fatal("expected compare section")
	}
}

func TestRenderHTMLTable(t *testing.T) {
	labels := []string{"#", "Title", "URL"}
	rows := [][]string{{"Hello", "https://example.com/"}}
	html := RenderHTMLTable(labels, rows, 1)
	if !strings.Contains(html, "outputData") {
		t.Fatal("expected table id")
	}
	if !strings.Contains(html, "Hello") {
		t.Fatal("expected row data")
	}
	if !strings.Contains(html, "Total number of links") {
		t.Fatal("expected total line")
	}
}

func TestDiffSummary_NoDiff(t *testing.T) {
	diff := DiffResult{}
	html := DiffSummary(diff)
	if !strings.Contains(html, "No changes detected") {
		t.Fatal("expected no changes message")
	}
}

func TestDiffSummary_WithChanges(t *testing.T) {
	diff := DiffResult{
		Added: []DiffRow{
			{Title: "New Post", URL: "https://example.com/new", PostType: "post", PostStatus: "publish", Author: "admin", Changed: []string{"new"}, Flags: []string{"published"}, Suspicious: true},
		},
		Suspicious: 1,
	}
	html := DiffSummary(diff)
	if !strings.Contains(html, "Added") {
		t.Fatal("expected Added section")
	}
	if !strings.Contains(html, "New Post") {
		t.Fatal("expected new post title")
	}
	if !strings.Contains(html, "eau-suspicious") {
		t.Fatal("expected suspicious class")
	}
	if !strings.Contains(html, "eau-badge-new") {
		t.Fatal("expected new badge")
	}
}

func TestSettingsLink(t *testing.T) {
	html := SettingsLink("admin.php?page=extract-all-urls-settings")
	if !strings.Contains(html, "Export URLs") {
		t.Fatal("expected link text")
	}
	if !strings.Contains(html, "extract-all-urls-settings") {
		t.Fatal("expected URL")
	}
}
