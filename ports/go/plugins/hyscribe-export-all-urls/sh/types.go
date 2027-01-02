// SPDX-License-Identifier: AGPL-3.0-or-later

// Package sh is the pure logic of hyscribe-export-all-urls: types, HTML
// rendering, CSV/JSON formatting, and field definitions. It imports nothing
// from hs/ or internal/ so that native go test runs it.
package sh

// ExportOptions holds the sanitized export form submission.
type ExportOptions struct {
	PostType      string
	ExportType    string // "text" (CSV), "json", "here" (display)
	ExportFields  []string
	PostStatus    []string
	PostAuthor    string
	ExcludeDomain bool
	Number        string // "all" or "range"
	Offset        string // "all" or numeric
	PostPerPage   string // "all" or numeric
	CSVName       string
	PostsFrom     string
	PostsUpto     string
	LangScope     string // "all" or "default"
}

// PostRow holds one row of export data, keyed by field key.
type PostRow struct {
	ID            string
	Title         string
	URL           string
	Status        string
	Categories    string
	CategoryURLs  string
	Tags          string
	TagURLs       string
	Author        string
	PublishedDate string
	ModifiedDate  string
	WordCount     string
	Excerpt       string
	FeaturedImage string
	CommentCount  string
	Slug          string
	PostType      string
}

// Snapshot is a saved site fingerprint.
type Snapshot struct {
	ID          string
	CreatedAt   string
	Label       string
	PostCount   string
	Fingerprint string
}

// SnapshotItem is one post's fingerprint within a snapshot.
type SnapshotItem struct {
	PostID      string
	PostType    string
	PostStatus  string
	AuthorID    string
	Slug        string
	URL         string
	Title       string
	ModifiedGMT string
	ContentHash string
	TaxHash     string
	MetaHash    string
	FeaturedID  string
}

// DiffRow is one row in a snapshot comparison result.
type DiffRow struct {
	PostID     string
	Title      string
	URL        string
	PostType   string
	PostStatus string
	Author     string
	Changed    []string
	Flags      []string
	Suspicious bool
}

// DiffResult holds the full comparison between two snapshots.
type DiffResult struct {
	Added      []DiffRow
	Removed    []DiffRow
	Modified   []DiffRow
	Suspicious int
}

// FieldDef defines one export column.
type FieldDef struct {
	Key   string
	Label string
	Group string
}

// FieldGroup defines a UI group of export fields.
type FieldGroup struct {
	Key         string
	Label       string
	Collapsed   bool
	Description string
}

// FieldPreset defines a quick-select preset.
type FieldPreset struct {
	Label  string
	Fields []string
}
