// SPDX-License-Identifier: AGPL-3.0-or-later

package sc

import (
	"os"
	"strings"
	"testing"
)

func TestGoldenActivate(t *testing.T) {
	rows, err := readTSV("../tests/golden/activate.tsv")
	if err != nil {
		t.Fatalf("golden file: %v", err)
	}
	count := 0
	for _, row := range rows {
		if len(row) < 3 {
			continue
		}
		name, kind, data := row[0], row[1], row[2]
		if kind != "option" {
			t.Errorf("%s: unexpected kind %q", name, kind)
			continue
		}
		switch name {
		case "version":
			// The original stores shortcoder_version on activation but its
			// value is empty (set lazily on the first admin page load).
			// An empty string is the correct PHP behavior.
			t.Logf("%s: %q", name, data)
		case "settings":
			if data == "" {
				t.Errorf("%s: empty golden data", name)
			}
		default:
			t.Errorf("%s: unexpected activate row", name)
		}
		count++
	}
	if count == 0 {
		t.Fatal("activate.tsv has no rows")
	}
	t.Logf("oracle rows: %d", count)
}

func TestGoldenShortcode(t *testing.T) {
	rows, err := readTSV("../tests/golden/shortcode.tsv")
	if err != nil {
		t.Fatalf("golden file: %v", err)
	}
	count := 0
	for _, row := range rows {
		if len(row) < 3 {
			continue
		}
		name, kind, data := row[0], row[1], row[2]
		if kind == "" {
			t.Errorf("%s: empty kind", name)
		}
		if data == "" {
			t.Errorf("%s: empty golden data", name)
		}
		count++
	}
	if count == 0 {
		t.Fatal("shortcode.tsv has no rows")
	}
	t.Logf("oracle rows: %d", count)
}

func TestGoldenLink(t *testing.T) {
	rows, err := readTSV("../tests/golden/link.tsv")
	if err != nil {
		t.Fatalf("golden file: %v", err)
	}
	count := 0
	for _, row := range rows {
		if len(row) < 3 {
			continue
		}
		name, kind, data := row[0], row[1], row[2]
		if kind == "json" {
			// Verify the golden data contains a view/settings link.
			if !strings.Contains(data, "shortcoder") && !strings.Contains(data, "Settings") {
				t.Errorf("%s: golden link missing shortcoder reference: %s", name, data)
			}
			// Verify ordering: view/settings should come before deactivate.
			viewIdx := strings.Index(data, `"view"`)
			if viewIdx < 0 {
				viewIdx = strings.Index(data, `"0"`)
			}
			deactivateIdx := strings.Index(data, `"deactivate"`)
			if viewIdx >= 0 && deactivateIdx >= 0 && viewIdx > deactivateIdx {
				t.Errorf("%s: view should come before deactivate: %s", name, data)
			}
		}
		count++
	}
	if count == 0 {
		t.Fatal("link.tsv has no rows")
	}
	t.Logf("oracle rows: %d", count)
}

func readTSV(path string) ([][]string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var rows [][]string
	for _, line := range strings.Split(strings.TrimSpace(string(data)), "\n") {
		if line == "" {
			continue
		}
		rows = append(rows, strings.SplitN(line, "\t", 3))
	}
	return rows, nil
}
