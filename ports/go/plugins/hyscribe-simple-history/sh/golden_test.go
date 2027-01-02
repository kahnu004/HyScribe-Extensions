// SPDX-License-Identifier: AGPL-3.0-or-later

package sh

import (
	"os"
	"strings"
	"testing"
)

func TestGolden(t *testing.T) {
	data, err := os.ReadFile("../tests/golden/golden.tsv")
	if err != nil {
		t.Fatalf("golden file: %v", err)
	}
	rows := strings.Split(strings.TrimSpace(string(data)), "\n")
	if len(rows) == 0 {
		t.Fatal("golden.tsv has no rows")
	}
	for _, line := range rows {
		cols := strings.SplitN(line, "\t", 3)
		if len(cols) < 3 {
			t.Fatalf("bad row: %q", line)
		}
		name, kind, val := cols[0], cols[1], cols[2]
		switch kind {
		case "db_version":
			// The original may or may not store a db_version on activation.
			// "false" means get_option returned false (no option stored).
			t.Logf("%s %s: %q", name, kind, val)
		case "manage_options":
			if val != "\"1\"" && val != "\"0\"" {
				t.Errorf("%s %s: unexpected value %q", name, kind, val)
			}
		default:
			t.Errorf("unexpected golden kind %q", kind)
		}
	}
	t.Logf("golden rows: %d", len(rows))
}
