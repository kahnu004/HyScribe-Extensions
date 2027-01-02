// SPDX-License-Identifier: AGPL-3.0-or-later

package sh

// CreateEventsSQL returns the CREATE TABLE for the events table.
func CreateEventsSQL(table, charsetCollate string) string {
	return "CREATE TABLE " + table + ` (
  id bigint(20) NOT NULL AUTO_INCREMENT,
  date datetime NOT NULL,
  logger varchar(30) DEFAULT NULL,
  level varchar(20) DEFAULT NULL,
  message varchar(255) DEFAULT NULL,
  occasionsID varchar(32) DEFAULT NULL,
  initiator varchar(16) DEFAULT NULL,
  PRIMARY KEY  (id),
  KEY date (date),
  KEY loggerdate (logger,date)
) ` + charsetCollate + ";"
}

// CreateContextsSQL returns the CREATE TABLE for the contexts table.
func CreateContextsSQL(table, charsetCollate string) string {
	return "CREATE TABLE " + table + ` (
  context_id bigint(20) unsigned NOT NULL AUTO_INCREMENT,
  history_id bigint(20) unsigned NOT NULL,
  ` + "`key`" + ` varchar(255) DEFAULT NULL,
  value longtext,
  PRIMARY KEY  (context_id),
  KEY history_id (history_id),
  KEY ` + "`key`" + ` (` + "`key`" + `(191))
) ` + charsetCollate + ";"
}

// InsertEventSQL returns the INSERT statement for a new event.
// Caller must supply bound parameters for date, logger, level, message,
// occasionsID, and initiator.
func InsertEventSQL(table string) string {
	return "INSERT INTO " + table + " (date, logger, level, message, occasionsID, initiator) VALUES (%s, %s, %s, %s, %s, %s)"
}

// InsertContextSQL returns the INSERT statement for a context row.
// Caller must supply bound parameters for history_id, key, and value.
func InsertContextSQL(table string) string {
	return "INSERT INTO " + table + " (history_id, `key`, value) VALUES (%d, %s, %s)"
}

// SelectEventsSQL returns the SELECT statement for querying events.
func SelectEventsSQL(eventsTable string, q LogQuery) (string, bool) {
	sql := "SELECT id, date, logger, level, message, occasionsID, initiator FROM " + eventsTable
	var where []string
	hasArgs := false

	if q.Search != "" {
		where = append(where, "message LIKE %s")
		hasArgs = true
	}
	if len(q.LogLevels) > 0 {
		placeholders := ""
		for i := range q.LogLevels {
			if i > 0 {
				placeholders += ", "
			}
			placeholders += "%s"
		}
		where = append(where, "level IN ("+placeholders+")")
		hasArgs = true
	}
	if len(q.Loggers) > 0 {
		placeholders := ""
		for i := range q.Loggers {
			if i > 0 {
				placeholders += ", "
			}
			placeholders += "%s"
		}
		where = append(where, "logger IN ("+placeholders+")")
		hasArgs = true
	}
	if q.DateFrom != "" {
		where = append(where, "date >= %s")
		hasArgs = true
	}
	if q.DateTo != "" {
		where = append(where, "date <= %s")
		hasArgs = true
	}

	if len(where) > 0 {
		sql += " WHERE "
		for i, w := range where {
			if i > 0 {
				sql += " AND "
			}
			sql += w
		}
	}

	sql += " ORDER BY id DESC"

	limit := q.PerPage
	if limit <= 0 {
		limit = 20
	}
	offset := 0
	if q.Page > 1 {
		offset = (q.Page - 1) * limit
	}
	sql += " LIMIT " + itoa(limit) + " OFFSET " + itoa(offset)

	return sql, hasArgs
}

// CountEventsSQL returns a COUNT query for total events matching filters.
func CountEventsSQL(eventsTable string) string {
	return "SELECT COUNT(*) AS cnt FROM " + eventsTable
}

// SelectContextsSQL returns the query to fetch contexts for a given event ID.
func SelectContextsSQL(contextsTable string) string {
	return "SELECT `key`, value FROM " + contextsTable + " WHERE history_id = %d"
}

// PurgeSQL returns the DELETE for events older than a given number of days.
func PurgeSQL(eventsTable, contextsTable string) string {
	return "DELETE e, c FROM " + eventsTable + " e LEFT JOIN " + contextsTable +
		" c ON c.history_id = e.id WHERE e.date < DATE_SUB(NOW(), INTERVAL %d DAY)"
}

// ClearSQL returns the TRUNCATE statements for both tables.
func ClearSQL(eventsTable, contextsTable string) [2]string {
	return [2]string{
		"TRUNCATE TABLE " + contextsTable,
		"TRUNCATE TABLE " + eventsTable,
	}
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var buf [20]byte
	i := len(buf)
	neg := n < 0
	if neg {
		n = -n
	}
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	if neg {
		i--
		buf[i] = '-'
	}
	return string(buf[i:])
}
