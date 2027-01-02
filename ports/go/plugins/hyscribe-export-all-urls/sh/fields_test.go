// SPDX-License-Identifier: AGPL-3.0-or-later

package sh

import "testing"

func TestAllFields(t *testing.T) {
	fields := AllFields()
	if len(fields) != 17 {
		t.Fatalf("expected 17 fields, got %d", len(fields))
	}
	// Check first and last
	if fields[0].Key != "p_id" {
		t.Fatalf("first field key = %q, want p_id", fields[0].Key)
	}
	if fields[16].Key != "post_type" {
		t.Fatalf("last field key = %q, want post_type", fields[16].Key)
	}
}

func TestGroups(t *testing.T) {
	groups := Groups()
	if len(groups) != 4 {
		t.Fatalf("expected 4 groups, got %d", len(groups))
	}
	if groups[0].Key != "core" {
		t.Fatalf("first group = %q, want core", groups[0].Key)
	}
}

func TestLabelsFor(t *testing.T) {
	labels := LabelsFor([]string{"title", "url"}, false)
	if len(labels) != 2 {
		t.Fatalf("expected 2 labels, got %d", len(labels))
	}
	if labels[0] != "Title" || labels[1] != "URL" {
		t.Fatalf("labels = %v", labels)
	}

	withHash := LabelsFor([]string{"title"}, true)
	if len(withHash) != 2 || withHash[0] != "#" {
		t.Fatalf("withHash = %v", withHash)
	}
}

func TestPresets(t *testing.T) {
	presets := Presets()
	if len(presets) != 3 {
		t.Fatalf("expected 3 presets, got %d", len(presets))
	}
	if presets[0].Label != "SEO basics" {
		t.Fatalf("first preset = %q", presets[0].Label)
	}
}

func TestFieldsByGroup(t *testing.T) {
	byGroup := FieldsByGroup()
	if len(byGroup["core"]) != 4 {
		t.Fatalf("core group has %d fields, want 4", len(byGroup["core"]))
	}
	if len(byGroup["taxonomy"]) != 4 {
		t.Fatalf("taxonomy group has %d fields, want 4", len(byGroup["taxonomy"]))
	}
}
