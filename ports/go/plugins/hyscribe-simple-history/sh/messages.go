// SPDX-License-Identifier: AGPL-3.0-or-later

package sh

// FormatMessage formats a log message with its context values.
// Messages use {placeholders} which are replaced with context values.
func FormatMessage(message string, contexts []Context) string {
	if len(contexts) == 0 {
		return message
	}
	ctx := make(map[string]string, len(contexts))
	for _, c := range contexts {
		ctx[c.Key] = c.Value
	}
	var b []byte
	for i := 0; i < len(message); i++ {
		if message[i] == '{' {
			end := -1
			for j := i + 1; j < len(message); j++ {
				if message[j] == '}' {
					end = j
					break
				}
			}
			if end > 0 {
				key := message[i+1 : end]
				if val, ok := ctx[key]; ok {
					b = append(b, EscHTML(val)...)
					i = end
					continue
				}
			}
		}
		b = append(b, message[i])
	}
	return string(b)
}

// PostMessages are the messages for the post logger.
var PostMessages = map[string]string{
	"post_created":  "Created {post_type} \"{post_title}\"",
	"post_updated":  "Updated {post_type} \"{post_title}\"",
	"post_trashed":  "Moved {post_type} \"{post_title}\" to the trash",
	"post_deleted":  "Deleted {post_type} \"{post_title}\"",
	"post_restored": "Restored {post_type} \"{post_title}\" from the trash",
}

// UserMessages are the messages for the user logger.
var UserMessages = map[string]string{
	"user_logged_in":                "Logged in",
	"user_logged_out":               "Logged out",
	"user_login_failed":             "Failed to login with username \"{login_user_login}\" (incorrect password)",
	"user_unknown_login_failed":     "Failed to login with username \"{failed_login_username}\" (username does not exist)",
	"user_updated_profile":          "Edited their profile",
	"user_created":                  "Created user {created_user_login} with role {created_user_role}",
	"user_deleted":                  "Deleted user {deleted_user_login} ({deleted_user_email})",
	"user_role_updated":             "Changed role for user {edited_user_login} from {old_role} to {new_role}",
	"user_requested_password_reset": "Requested a password reset link",
	"user_password_reseted":         "Reset their password",
}

// PluginMessages are the messages for the plugin logger.
var PluginMessages = map[string]string{
	"plugin_activated":   "Activated plugin \"{plugin_name}\"",
	"plugin_deactivated": "Deactivated plugin \"{plugin_name}\"",
	"plugin_installed":   "Installed plugin \"{plugin_name}\"",
	"plugin_updated":     "Updated plugin \"{plugin_name}\" from {plugin_prev_version} to {plugin_version}",
	"plugin_deleted":     "Deleted plugin \"{plugin_name}\"",
}

// OptionMessages are the messages for the options logger.
var OptionMessages = map[string]string{
	"option_updated": "Updated option \"{option}\"",
}

// CommentMessages are the messages for the comment logger.
var CommentMessages = map[string]string{
	"anon_comment_added":     "An anonymous comment was added to \"{comment_post_title}\"",
	"user_comment_added":     "Added a comment to \"{comment_post_title}\"",
	"comment_status_approve": "Approved a comment on \"{comment_post_title}\"",
	"comment_status_hold":    "Unapproved a comment on \"{comment_post_title}\"",
	"comment_status_spam":    "Marked a comment on \"{comment_post_title}\" as spam",
	"comment_status_trash":   "Trashed a comment on \"{comment_post_title}\"",
	"comment_untrashed":      "Restored a comment on \"{comment_post_title}\" from the trash",
	"comment_deleted":        "Deleted a comment on \"{comment_post_title}\"",
	"comment_edited":         "Edited a comment on \"{comment_post_title}\"",
}

// TermMessages are the messages for the taxonomy logger.
var TermMessages = map[string]string{
	"created_term": "Created {term_taxonomy} \"{term_name}\"",
	"edited_term":  "Edited {term_taxonomy} \"{term_name}\"",
	"deleted_term": "Deleted {term_taxonomy} \"{term_name}\"",
}

// MediaMessages are the messages for the media logger.
var MediaMessages = map[string]string{
	"attachment_created": "Uploaded \"{attachment_title}\"",
	"attachment_updated": "Updated \"{attachment_title}\"",
	"attachment_deleted": "Deleted \"{attachment_title}\"",
}

// ThemeMessages are the messages for the theme logger.
var ThemeMessages = map[string]string{
	"theme_switched":  "Switched theme to \"{new_theme}\" from \"{old_theme}\"",
	"theme_installed": "Installed theme \"{theme_name}\"",
	"theme_updated":   "Updated theme \"{theme_name}\"",
	"theme_deleted":   "Deleted theme \"{theme_name}\"",
}

// SelfMessages are the messages for the self-logger.
var SelfMessages = map[string]string{
	"cleared_log":   "Cleared the log",
	"purged_events": "Purged old events",
}

// MessageForKey returns the human-readable message template for a logger and
// message key, or the key itself if unknown.
func MessageForKey(logger, key string) string {
	var msgs map[string]string
	switch logger {
	case LoggerPost:
		msgs = PostMessages
	case LoggerUser:
		msgs = UserMessages
	case LoggerPlugin:
		msgs = PluginMessages
	case LoggerOptions:
		msgs = OptionMessages
	case LoggerComment:
		msgs = CommentMessages
	case LoggerTerm:
		msgs = TermMessages
	case LoggerMedia:
		msgs = MediaMessages
	case LoggerTheme:
		msgs = ThemeMessages
	case LoggerSelf:
		msgs = SelfMessages
	}
	if msgs != nil {
		if m, ok := msgs[key]; ok {
			return m
		}
	}
	return key
}
