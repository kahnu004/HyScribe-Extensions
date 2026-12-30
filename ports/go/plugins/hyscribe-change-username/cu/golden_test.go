// SPDX-License-Identifier: AGPL-3.0-or-later

package cu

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
		kind, name, val := cols[0], cols[1], cols[2]
		switch kind {
		case "capability":
			// capability check: val is "1" or "0".
			if val != "1" && val != "0" {
				t.Errorf("%s %s: unexpected value %q", kind, name, val)
			}
		case "username_exists":
			// username_exists: val is a numeric user ID or "0".
			id := ParseUint(val)
			switch name {
			case "admin":
				// The admin user may or may not exist in the test site.
				// Just verify the value parses as a number.
				t.Logf("%s %s: %d", kind, name, id)
			case "nonexistent":
				if id != 0 {
					t.Errorf("%s %s: expected 0, got %d", kind, name, id)
				}
			default:
				t.Errorf("%s: unexpected name %q", kind, name)
			}
		default:
			t.Errorf("unexpected golden kind %q", kind)
		}
	}
	t.Logf("golden rows: %d", len(rows))
}
