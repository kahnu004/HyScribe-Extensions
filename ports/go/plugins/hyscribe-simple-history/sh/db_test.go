// SPDX-License-Identifier: AGPL-3.0-or-later

package sh

import (
	"strings"
	"testing"
)

func TestCreateEventsSQL(t *testing.T) {
	sql := CreateEventsSQL("wp_simple_history", "DEFAULT CHARACTER SET utf8mb4")
	if !strings.Contains(sql, "CREATE TABLE wp_simple_history") {
		t.Fatalf("missing CREATE TABLE: %s", sql)
	}
	if !strings.Contains(sql, "id bigint(20) NOT NULL AUTO_INCREMENT") {
		t.Fatalf("missing id column: %s", sql)
	}
	if !strings.Contains(sql, "PRIMARY KEY  (id)") {
		t.Fatalf("missing PRIMARY KEY: %s", sql)
	}
	if !strings.Contains(sql, "KEY loggerdate (logger,date)") {
		t.Fatalf("missing loggerdate index: %s", sql)
	}
}

func TestCreateContextsSQL(t *testing.T) {
	sql := CreateContextsSQL("wp_simple_history_contexts", "DEFAULT CHARACTER SET utf8mb4")
	if !strings.Contains(sql, "CREATE TABLE wp_simple_history_contexts") {
		t.Fatalf("missing CREATE TABLE: %s", sql)
	}
	if !strings.Contains(sql, "history_id bigint(20) unsigned NOT NULL") {
		t.Fatalf("missing history_id column: %s", sql)
	}
	if !strings.Contains(sql, "KEY history_id (history_id)") {
		t.Fatalf("missing history_id index: %s", sql)
	}
}

func TestInsertEventSQL(t *testing.T) {
	sql := InsertEventSQL("wp_simple_history")
	if !strings.Contains(sql, "INSERT INTO wp_simple_history") {
		t.Fatalf("missing INSERT INTO: %s", sql)
	}
	if strings.Count(sql, "%s") != 6 {
		t.Fatalf("expected 6 placeholders, got %d: %s", strings.Count(sql, "%s"), sql)
	}
}

func TestSelectEventsSQL(t *testing.T) {
	q := LogQuery{Page: 1, PerPage: 10}
	sql, hasArgs := SelectEventsSQL("wp_simple_history", q)
	if hasArgs {
		t.Fatalf("expected no args for empty query")
	}
	if !strings.Contains(sql, "ORDER BY id DESC") {
		t.Fatalf("missing ORDER BY: %s", sql)
	}
	if !strings.Contains(sql, "LIMIT 10 OFFSET 0") {
		t.Fatalf("missing LIMIT: %s", sql)
	}
}

func TestSelectEventsSQL_WithSearch(t *testing.T) {
	q := LogQuery{Page: 2, PerPage: 5, Search: "test"}
	sql, hasArgs := SelectEventsSQL("wp_simple_history", q)
	if !hasArgs {
		t.Fatalf("expected args for search query")
	}
	if !strings.Contains(sql, "message LIKE %s") {
		t.Fatalf("missing search clause: %s", sql)
	}
	if !strings.Contains(sql, "LIMIT 5 OFFSET 5") {
		t.Fatalf("missing pagination: %s", sql)
	}
}

func TestPurgeSQL(t *testing.T) {
	sql := PurgeSQL("wp_simple_history", "wp_simple_history_contexts")
	if !strings.Contains(sql, "DELETE e, c FROM wp_simple_history") {
		t.Fatalf("missing DELETE: %s", sql)
	}
	if !strings.Contains(sql, "INTERVAL %d DAY") {
		t.Fatalf("missing INTERVAL: %s", sql)
	}
}

func TestClearSQL(t *testing.T) {
	stmts := ClearSQL("wp_simple_history", "wp_simple_history_contexts")
	if !strings.Contains(stmts[0], "TRUNCATE TABLE wp_simple_history_contexts") {
		t.Fatalf("missing contexts TRUNCATE: %s", stmts[0])
	}
	if !strings.Contains(stmts[1], "TRUNCATE TABLE wp_simple_history") {
		t.Fatalf("missing events TRUNCATE: %s", stmts[1])
	}
}
