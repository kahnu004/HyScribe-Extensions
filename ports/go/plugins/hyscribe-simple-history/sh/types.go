// SPDX-License-Identifier: AGPL-3.0-or-later

// Package sh is the pure logic of hyscribe-simple-history: event types,
// queries, HTML rendering, and settings. It imports nothing from hs/ or
// internal/ so that native go test runs it.
package sh

// Event is one log row.
type Event struct {
	ID          string
	Date        string
	Logger      string
	Level       string
	Message     string
	OccasionsID string
	Initiator   string
}

// Context is a key-value pair for an event.
type Context struct {
	Key   string
	Value string
}

// LogEntry is an event with its context and occasions count.
type LogEntry struct {
	Event
	Contexts   []Context
	Occasions  int
	UserID     string
	UserLogin  string
	UserEmail  string
	IPAddress  string
	MessageKey string
}

// LogQuery holds the parameters for querying the log.
type LogQuery struct {
	Page      int
	PerPage   int
	Search    string
	LogLevels []string
	Loggers   []string
	DateFrom  string
	DateTo    string
	UserID    string
}

// LogResult holds query results.
type LogResult struct {
	Entries    []LogEntry
	Total      int
	TotalPages int
	Page       int
}

// Settings holds the plugin settings, matching the PHP plugin's option names.
type Settings struct {
	ShowOnDashboard       bool
	ShowInAdminBar        bool
	MenuPageLocation      string
	PagerSize             int
	PagerSizeDashboard    int
	RetentionDays         int
	EmailReportEnabled    bool
	EmailReportAdmin      bool
	EmailReportRecipients string
}

// LogLevel constants.
const (
	LevelEmergency = "emergency"
	LevelAlert     = "alert"
	LevelCritical  = "critical"
	LevelError     = "error"
	LevelWarning   = "warning"
	LevelNotice    = "notice"
	LevelInfo      = "info"
	LevelDebug     = "debug"
)

// Initiator constants.
const (
	InitiatorUser    = "wp_user"
	InitiatorCron    = "wp_cron"
	InitiatorPlugin  = "wp"
	InitiatorWebUser = "web_user"
	InitiatorOther   = "other"
)

// Logger slugs for the built-in loggers.
const (
	LoggerPost    = "SimplePostLogger"
	LoggerUser    = "SimpleUserLogger"
	LoggerPlugin  = "SimplePluginLogger"
	LoggerOptions = "SimpleOptionsLogger"
	LoggerComment = "SimpleCommentsLogger"
	LoggerTerm    = "SimpleCategoriesLogger"
	LoggerMedia   = "SimpleMediaLogger"
	LoggerSelf    = "SimpleHistoryLogger"
	LoggerTheme   = "SimpleThemeLogger"
)
