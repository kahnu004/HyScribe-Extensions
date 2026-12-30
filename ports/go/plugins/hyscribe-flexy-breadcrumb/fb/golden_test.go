// SPDX-License-Identifier: AGPL-3.0-or-later

package fb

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
			t.Errorf("row has fewer than 3 columns: %v", row)
			continue
		}
		name, kind, data := row[0], row[1], row[2]
		if kind != "option" {
			t.Errorf("%s: unexpected kind %q", name, kind)
		}
		if data == "" {
			t.Errorf("%s: empty golden data", name)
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
		name, _, data := row[0], row[1], row[2]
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

func TestGoldenSettings(t *testing.T) {
	rows, err := readTSV("../tests/golden/settings.tsv")
	if err != nil {
		t.Fatalf("golden file: %v", err)
	}
	count := 0
	for _, row := range rows {
		if len(row) < 3 {
			continue
		}
		name, _, data := row[0], row[1], row[2]
		if data == "" {
			t.Errorf("%s: empty golden data", name)
		}
		count++
	}
	if count == 0 {
		t.Fatal("settings.tsv has no rows")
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
