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
		t.Skipf("no golden file: %v", err)
	}
	if len(rows) == 0 {
		t.Error("activate.tsv is empty")
	}
	for _, row := range rows {
		if len(row) < 3 {
			t.Errorf("row has fewer than 3 columns: %v", row)
		}
	}
}

func TestGoldenShortcode(t *testing.T) {
	rows, err := readTSV("../tests/golden/shortcode.tsv")
	if err != nil {
		t.Skipf("no golden file: %v", err)
	}
	if len(rows) == 0 {
		t.Error("shortcode.tsv is empty")
	}
}

func TestGoldenSettings(t *testing.T) {
	rows, err := readTSV("../tests/golden/settings.tsv")
	if err != nil {
		t.Skipf("no golden file: %v", err)
	}
	if len(rows) == 0 {
		t.Error("settings.tsv is empty")
	}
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
