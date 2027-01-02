// SPDX-License-Identifier: AGPL-3.0-or-later

package sh

import (
	"os"
	"strings"
	"testing"
)

// readTSV reads a TSV file and returns rows as slices of fields.
// The first row is the header.
func readTSV(t *testing.T, path string) [][]string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("cannot read golden file %s: %v", path, err)
	}
	lines := strings.Split(strings.TrimRight(string(data), "\n"), "\n")
	var rows [][]string
	for _, line := range lines {
		rows = append(rows, strings.Split(line, "\t"))
	}
	return rows
}

func TestGoldenActivate(t *testing.T) {
	rows := readTSV(t, "../tests/golden/activate.tsv")
	if len(rows) < 2 {
		t.Fatalf("activate.tsv has no data rows")
	}

	// Verify header.
	if rows[0][0] != "key" || rows[0][1] != "value" {
		t.Fatalf("unexpected header: %v", rows[0])
	}

	// Expected defaults from createTables in main.go.
	defaults := map[string]string{
		"simple_history_db_version":                    "10",
		"simple_history_show_on_dashboard":             "1",
		"simple_history_show_as_page":                  "1",
		"simple_history_show_in_admin_bar":             "1",
		"simple_history_menu_page_location":            "top",
		"simple_history_pager_size":                    "20",
		"simple_history_pager_size_dashboard":          "5",
		"simple_history_retention_days":                "60",
		"simple_history_enable_rss_feed":               "0",
		"simple_history_detective_mode_enabled":        "0",
		"simple_history_experimental_features_enabled": "0",
		"simple_history_reactions_enabled":             "1",
		"simple_history_welcome_message_seen":          "seen",
	}

	for _, row := range rows[1:] {
		if len(row) < 2 {
			t.Fatalf("malformed row: %v", row)
		}
		key, goldenVal := row[0], row[1]
		expected, ok := defaults[key]
		if !ok {
			t.Fatalf("golden activate.tsv has unexpected key %q", key)
		}
		if goldenVal != expected {
			t.Fatalf("activate default %q: golden=%q, port=%q", key, goldenVal, expected)
		}
	}

	// Verify every default is covered in the golden file.
	goldenKeys := map[string]bool{}
	for _, row := range rows[1:] {
		goldenKeys[row[0]] = true
	}
	for key := range defaults {
		if !goldenKeys[key] {
			t.Fatalf("activate.tsv missing key %q", key)
		}
	}
}

func TestGoldenMessages(t *testing.T) {
	rows := readTSV(t, "../tests/golden/messages.tsv")
	if len(rows) < 2 {
		t.Fatalf("messages.tsv has no data rows")
	}

	// Verify header.
	if rows[0][0] != "logger" || rows[0][1] != "key" || rows[0][2] != "template" {
		t.Fatalf("unexpected header: %v", rows[0])
	}

	for _, row := range rows[1:] {
		if len(row) < 3 {
			t.Fatalf("malformed row: %v", row)
		}
		logger, key, goldenTemplate := row[0], row[1], row[2]
		portTemplate := MessageForKey(logger, key)
		if portTemplate != goldenTemplate {
			t.Fatalf("message %s/%s: golden=%q, port=%q", logger, key, goldenTemplate, portTemplate)
		}
	}
}
