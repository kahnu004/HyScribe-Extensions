// SPDX-License-Identifier: AGPL-3.0-or-later

package sh

// Groups returns the UI field groups in display order.
func Groups() []FieldGroup {
	return []FieldGroup{
		{Key: "core", Label: "Core", Collapsed: false},
		{Key: "taxonomy", Label: "Taxonomy", Collapsed: true},
		{Key: "author_dates", Label: "Author & Dates", Collapsed: true},
		{Key: "content", Label: "Content", Collapsed: true},
	}
}

// AllFields returns the ordered field registry matching the PHP plugin.
func AllFields() []FieldDef {
	return []FieldDef{
		{Key: "p_id", Label: "Post ID", Group: "core"},
		{Key: "title", Label: "Title", Group: "core"},
		{Key: "url", Label: "URL", Group: "core"},
		{Key: "status", Label: "Status", Group: "core"},
		{Key: "categories", Label: "Categories", Group: "taxonomy"},
		{Key: "category_urls", Label: "Category URLs", Group: "taxonomy"},
		{Key: "tags", Label: "Tags", Group: "taxonomy"},
		{Key: "tag_urls", Label: "Tag URLs", Group: "taxonomy"},
		{Key: "author", Label: "Author", Group: "author_dates"},
		{Key: "p_date", Label: "Published Date", Group: "author_dates"},
		{Key: "m_date", Label: "Modified Date", Group: "author_dates"},
		{Key: "word_count", Label: "Word Count", Group: "content"},
		{Key: "excerpt", Label: "Excerpt", Group: "content"},
		{Key: "featured_image", Label: "Featured Image URL", Group: "content"},
		{Key: "comment_count", Label: "Comment Count", Group: "content"},
		{Key: "slug", Label: "Slug", Group: "content"},
		{Key: "post_type", Label: "Post Type", Group: "content"},
	}
}

// Presets returns the quick-select presets.
func Presets() []FieldPreset {
	all := AllFields()
	allKeys := make([]string, len(all))
	for i, f := range all {
		allKeys[i] = f.Key
	}
	return []FieldPreset{
		{Label: "SEO basics", Fields: []string{"title", "url"}},
		{Label: "Full audit", Fields: allKeys},
		{Label: "None", Fields: nil},
	}
}

// LabelsFor returns the labels for the given field keys.
func LabelsFor(selected []string, withHash bool) []string {
	all := AllFields()
	m := make(map[string]string, len(all))
	for _, f := range all {
		m[f.Key] = f.Label
	}
	var labels []string
	if withHash {
		labels = append(labels, "#")
	}
	for _, k := range selected {
		if l, ok := m[k]; ok {
			labels = append(labels, l)
		}
	}
	return labels
}

// FieldsByGroup returns fields grouped by their group key.
func FieldsByGroup() map[string][]FieldDef {
	m := map[string][]FieldDef{}
	for _, f := range AllFields() {
		m[f.Group] = append(m[f.Group], f)
	}
	return m
}

// contains checks if a string is in a slice.
func contains(ss []string, s string) bool {
	for _, v := range ss {
		if v == s {
			return true
		}
	}
	return false
}
