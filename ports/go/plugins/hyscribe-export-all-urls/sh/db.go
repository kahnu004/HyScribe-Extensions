// SPDX-License-Identifier: AGPL-3.0-or-later

package sh

// CreateSnapshotsSQL returns the CREATE TABLE for the snapshots table.
func CreateSnapshotsSQL(table, charsetCollate string) string {
	return "CREATE TABLE " + table + ` (
  id bigint(20) unsigned NOT NULL AUTO_INCREMENT,
  created_at datetime NOT NULL,
  label varchar(191) NOT NULL DEFAULT '',
  post_count int(10) unsigned NOT NULL DEFAULT 0,
  fingerprint varchar(8) NOT NULL DEFAULT '1',
  PRIMARY KEY  (id)
) ` + charsetCollate + ";"
}

// CreateSnapshotItemsSQL returns the CREATE TABLE for the snapshot items table.
func CreateSnapshotItemsSQL(table, charsetCollate string) string {
	return "CREATE TABLE " + table + ` (
  id bigint(20) unsigned NOT NULL AUTO_INCREMENT,
  snapshot_id bigint(20) unsigned NOT NULL,
  post_id bigint(20) unsigned NOT NULL,
  post_type varchar(20) NOT NULL DEFAULT '',
  post_status varchar(20) NOT NULL DEFAULT '',
  author_id bigint(20) unsigned NOT NULL DEFAULT 0,
  slug varchar(200) NOT NULL DEFAULT '',
  url text,
  title text,
  modified_gmt varchar(20) NOT NULL DEFAULT '',
  content_hash char(64) NOT NULL DEFAULT '',
  tax_hash char(64) NOT NULL DEFAULT '',
  meta_hash char(64) NOT NULL DEFAULT '',
  featured_id bigint(20) unsigned NOT NULL DEFAULT 0,
  PRIMARY KEY  (id)
) ` + charsetCollate + ";"
}

// InsertSnapshotSQL returns the INSERT for a new snapshot row.
func InsertSnapshotSQL(table string) string {
	return "INSERT INTO " + table + " (created_at, label, post_count, fingerprint) VALUES (%s, %s, %d, %s)"
}

// InsertSnapshotItemSQL returns the INSERT for a snapshot item.
func InsertSnapshotItemSQL(table string) string {
	return "INSERT INTO " + table + " (snapshot_id, post_id, post_type, post_status, author_id, slug, url, title, modified_gmt, content_hash, tax_hash, meta_hash, featured_id) VALUES (%d, %d, %s, %s, %d, %s, %s, %s, %s, %s, %s, %s, %d)"
}

// SelectSnapshotsSQL returns all snapshots, newest first.
func SelectSnapshotsSQL(table string) string {
	return "SELECT id, created_at, label, post_count, fingerprint FROM " + table + " ORDER BY created_at DESC"
}

// SelectSnapshotSQL returns one snapshot by ID.
func SelectSnapshotSQL(table string) string {
	return "SELECT id, created_at, label, post_count, fingerprint FROM " + table + " WHERE id = %d"
}

// SelectSnapshotItemsSQL returns all items for a snapshot.
func SelectSnapshotItemsSQL(table string) string {
	return "SELECT post_id, post_type, post_status, author_id, slug, url, title, modified_gmt, content_hash, tax_hash, meta_hash, featured_id FROM " + table + " WHERE snapshot_id = %d"
}

// DeleteSnapshotItemsSQL deletes items for a snapshot.
func DeleteSnapshotItemsSQL(table string) string {
	return "DELETE FROM " + table + " WHERE snapshot_id = %d"
}

// DeleteSnapshotSQL deletes a snapshot row.
func DeleteSnapshotSQL(table string) string {
	return "DELETE FROM " + table + " WHERE id = %d"
}

// UpdateSnapshotCountSQL updates the post count for a snapshot.
func UpdateSnapshotCountSQL(table string) string {
	return "UPDATE " + table + " SET post_count = %d WHERE id = %d"
}

// ExportPostsSQL returns a query to fetch posts for export.
// The caller builds WHERE clauses and pagination from ExportOptions.
func ExportPostsSQL(postsTable string) string {
	return "SELECT ID, post_title, post_name, post_status, post_type, post_author, post_date, post_modified, post_content, post_excerpt, comment_count FROM " + postsTable
}
