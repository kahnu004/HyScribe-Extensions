# Simple History - Porting Spec

Complete feature and UI inventory of Simple History WordPress plugin v5.39.1.
Source: `/Users/kahnucharanswain/TantraProjects/hyscribe-workspace/tmp/simple-history-src/simple-history/`

---

## 1. Plugin Identity

| Field | Value |
|---|---|
| Plugin Name | `Simple History` |
| Plugin URI | `https://simple-history.com` |
| Text Domain | `simple-history` |
| Description | `Plugin that logs various things that occur in WordPress and then presents those events in a very nice GUI.` |
| Version | `5.39.1` |
| Requires at least | `6.3` |
| Requires PHP | `7.4` |
| Author | `Pär Thernström` |
| Author URI | `https://simple-history.com/` |
| License | `GPL2` |
| Main file | `simple-history/index.php` |
| PHP constant | `SIMPLE_HISTORY_VERSION = '5.39.1'` |
| SHA-256 of zip | `c701420ba168655e543a9f786db0b15d727056f006586fdf5adf01b2704360bc` |

The plugin boots by calling `Simple_History\Simple_History::get_instance()` at the bottom of `index.php`. The main class lives at `inc/class-simple-history.php`. All business logic is split into **services** (loaded unconditionally), **loggers** (loaded on `after_setup_theme`), and **dropins** (loaded on `after_setup_theme`).

---

## 2. Admin Menu Inventory

The plugin's menu location is controlled by the option `simple_history_menu_page_location`. Four values are possible: `top`, `bottom`, `inside_dashboard`, `inside_tools`. When set to `top` or `bottom` the plugin creates its own top-level menu. The submenu structure below applies to the `top`/`bottom` case.

### Top-level menu entry

| Field | Value |
|---|---|
| Menu title | `Simple History` |
| Page title | `History` |
| Slug | `simple_history_admin_menu_page` |
| Capability | result of `Helpers::get_view_history_capability()` (default `edit_posts`) |
| Icon | Base64 SVG (inline, the plugin's clock logo) |
| Service | `Admin_Pages::add_main_admin_pages()` via `add_action('admin_menu', ...)` |

### Submenu pages under Simple History (top/bottom location)

#### Event Log
| Field | Value |
|---|---|
| Menu title | `Event Log` |
| Page title | `Event Log - Simple History` |
| Slug | `simple_history_view_events_page` |
| Parent | `simple_history_admin_menu_page` |
| Capability | `Helpers::get_view_history_capability()` |
| Callback | `Admin_Pages::history_page_output()` |
| Order | 2 |
| Service | `Admin_Pages` (`inc/services/class-admin-pages.php`) |

The history page callback renders a `<div class="SimpleHistoryWrap">` wrapper. The actual event log is a React application mounted into `<div class="SimpleHistoryGuiWrap">`.

#### History Insights
| Field | Value |
|---|---|
| Menu title | `History Insights` |
| Page title | `History Insights - Simple History` |
| Slug | `simple_history_stats_page` |
| Parent | `simple_history_admin_menu_page` |
| Capability | `manage_options` |
| Callback | `Stats_Service::output_page()` |
| Icon | `bar_chart` |
| Order | 2 |
| Service | `Stats_Service` (`inc/services/class-stats-service.php`) |

The Insights page renders statistics powered by Chart.js (bundled at `js/chart.4.4.8.min.js`) and REST endpoints under `/simple-history/v1/stats/*`.

#### Export & Tools
| Field | Value |
|---|---|
| Menu title | `Export & Tools` |
| Page title | `Simple History Export & Tools` |
| Slug | `simple_history_tools` |
| Parent | `simple_history_admin_menu_page` |
| Capability | `manage_options` |
| Order | 3 |
| Service/Dropin | `Tools_Menu_Dropin` (`dropins/class-tools-menu-dropin.php`) |

Has a sub-tab:

- Overview subtab: slug `simple_history_tools_subtab_overview`, title `Tools Overview`
- Export subtab: slug `simple_history_tools_export`, page title `Export History`, from `Export_Dropin`

#### Settings
| Field | Value |
|---|---|
| Menu title | `Settings` |
| Page title | `Simple History Settings` |
| Slug | `simple_history_settings_page` |
| Parent | `simple_history_admin_menu_page` |
| Capability | `Helpers::get_view_settings_capability()` |
| Callback | `Setup_Settings_Page::settings_page_output()` |
| Order | 4 |
| Service | `Setup_Settings_Page` (`inc/services/class-setup-settings-page.php`) |

The Settings page redirects to its first child sub-tab on load.

#### Help & Support
| Field | Value |
|---|---|
| Menu title | `Help & Support` |
| Page title | `Simple History Help & Support` |
| Slug | `simple_history_help_support` |
| Parent | `simple_history_admin_menu_page` |
| Capability | `manage_options` |
| Service/Dropin | `Settings_Help_Support_Dropin` (`dropins/class-settings-help-support-dropin.php`) |

Sub-tab slug: `simple_history_help_support_general`.

#### Get Premium
| Field | Value |
|---|---|
| Menu title | `Get Premium` |
| Page title | `Get more features with Simple History add-ons` |
| Slug | `simple_history_promo_upsell` |
| Parent | `simple_history_admin_menu_page` |
| Service | `Admin_Page_Premium_Promo` (`inc/services/class-admin-page-premium-promo.php`) |

Added at priority 50 to ensure it is last.

### Settings page sub-tabs (under Settings menu)

All these sub-tabs are children of `general_settings_subtab_general` (the main Settings tab), which is itself a child of `simple_history_settings_page`.

| Sub-tab title | Slug | Service/class |
|---|---|---|
| General settings | `general_settings_subtab_settings_general` | `Setup_Settings_Page` |
| Email Reports | `general_settings_subtab_email_reports` | `Email_Report_Service` |
| Message Control (teaser) | `general_settings_subtab_message_control` | `Message_Control_Settings_Page_Teaser` |
| Failed login attempts (teaser) | `general_settings_subtab_failed_logins` | `Failed_Logins_Settings_Page_Teaser` |
| Alerts (teaser) | `general_settings_subtab_alerts` | `Alerts_Settings_Page_Teaser` |
| Log Forwarding | `general_settings_subtab_log_forwarding` | `Channels_Settings_Page` |
| Privacy & Data | `general_settings_subtab_privacy` | `Privacy_Settings_Page` |
| Licences | `general_settings_subtab_licenses` | `Licences_Settings_Page` |

The "Message Control", "Failed login attempts", and "Alerts" tabs are teaser pages that advertise premium features. The actual functionality is only available in the premium add-on.

---

## 3. Settings Fields Inventory

### General settings section

Section ID: `simple_history_settings_section_general`
Settings menu slug (page): `simple_history_settings_menu_slug`
Option group: `simple_history_settings_group`
Service: `Setup_Settings_Page` (`inc/services/class-setup-settings-page.php`)

| Option name | Field title | Field ID | Type | Default | Sanitize callback |
|---|---|---|---|---|---|
| `simple_history_show_on_dashboard` | Show history | `simple_history_show_where` | checkbox | `1` | `Helpers::sanitize_checkbox_input` |
| `simple_history_show_in_admin_bar` | Show history (admin bar) | `simple_history_show_where` | checkbox | `1` | `Helpers::sanitize_checkbox_input` |
| `simple_history_show_as_page` | (legacy, set in migration) | (no field) | checkbox | `1` | `Helpers::sanitize_checkbox_input` |
| `simple_history_menu_page_location` | History menu position | `simple_history_menu_page_location` | radio | `top` | `sanitize_text_field` |
| `simple_history_pager_size` | Items per page (log page) | `simple_history_number_of_items` | select | `20` | (none) |
| `simple_history_pager_size_dashboard` | Items per page (dashboard) | `simple_history_number_of_items` | select | `5` | (none) |

The "Clear log" button is a link (not a settings field in the DB sense) added via `add_settings_field('simple_history_clear_log', ...)` only when `Helpers::user_can_clear_log()` returns true.

The four radio values for `simple_history_menu_page_location`:
- `top` = Top of main menu
- `bottom` = Bottom of main menu
- `inside_dashboard` = Inside dashboard menu item
- `inside_tools` = Inside tools menu item

### Email Reports section

Section ID: `simple_history_email_report_section`
Settings page slug: `simple_history_settings_menu_slug_email_reports`
Option group: `simple_history_settings_group_email_reports`
Service: `Email_Report_Service` (`inc/services/class-email-report-service.php`)

| Option name | Field title | Type | Default | Sanitize callback |
|---|---|---|---|---|
| `simple_history_email_report_enabled` | Enable | boolean | `false` | `Email_Report_Service::sanitize_enabled` |
| `simple_history_email_report_include_admin` | (site admin checkbox) | string | (none, absence is meaningful) | `Email_Report_Service::sanitize_include_admin` |
| `simple_history_email_report_recipients` | Recipients | string | `''` | `Email_Report_Service::sanitize_email_recipients` |

Fields added:
- `simple_history_email_report_enabled` - icon `mark_email_unread`
- `simple_history_email_report_recipients` - icon `group_add`
- `simple_history_email_report_preview` - icon `preview`, no associated option, just renders preview button

### Privacy & Data section

Section ID: `simple_history_settings_section_privacy_compliance`
Settings page slug: `simple_history_settings_menu_slug_privacy`
Service: `Privacy_Settings_Page` (`inc/services/class-privacy-settings-page.php`)

No `register_setting` calls; the section is informational only, describing the GDPR export/erase integration.

### Log Forwarding section

Service: `Channels_Settings_Page` (`inc/services/class-channels-settings-page.php`)

One `register_setting` call:
- Option: `simple_history_channel_file` (for the file channel configuration)

Additional fields are added by channel classes calling `$channel->add_settings_fields(...)`.

---

## 4. Options Inventory

Read from `uninstall.php`. All options deleted on uninstall:

| Option name | Description |
|---|---|
| `simple_history_db_version` | Database schema version (int, current = 10) |
| `simple_history_pager_size` | Events per page on the log page (default 20) |
| `simple_history_pager_size_dashboard` | Events per page on the dashboard widget (default 5) |
| `simple_history_rss_secret` | Secret key for the RSS feed URL |
| `simple_history_enable_rss_feed` | Whether RSS feed is enabled (0 or 1) |
| `simple_history_show_on_dashboard` | Show log widget on dashboard (0 or 1) |
| `simple_history_show_as_page` | (legacy) Show as submenu under Dashboard (0 or 1) |
| `simple_history_show_in_admin_bar` | Show "View History" in admin bar (0 or 1, default 1) |
| `simple_history_detective_mode_enabled` | Enable detective mode (0 or 1, default 0) |
| `simple_history_experimental_features_enabled` | Enable experimental features (0 or 1, default 0) |
| `simple_history_install_date_gmt` | Install date in GMT (Y-m-d H:i:s) |
| `simple_history_welcome_message_seen` | Whether welcome message was seen (`seen` or missing) |
| `simple_history_auto_backfill_pending` | Whether auto backfill is pending (0 or 1) |
| `simple_history_auto_backfill_status` | Status of auto backfill |
| `simple_history_manual_backfill_status` | Status of manual backfill |
| `simple_history_core_files_integrity_results` | Cached integrity check results |
| `simple_history_total_logged_events_count` | Running total of logged events |
| `simple_history_email_report_enabled` | Email report enabled (boolean) |
| `simple_history_email_report_recipients` | Comma-separated email recipients |
| `simple_history_email_report_include_admin` | Include site admin in email report |
| `simple_history_mail_failures` | Mail failure data |
| `simple_history_mail_failure_window` | Mail failure time window |
| `simple_history_channel_file` | File channel configuration |
| `simple_history_retention_days` | Days to keep events (default 30 for new installs, 60 for existing) |
| `sh_core_failed_login_count` | Failed login count for suppression |
| `sh_core_failed_login_total_suppressed` | Total suppressed failed login events |
| `simple_history_menu_page_location` | Where to show the admin menu (default `top`) |
| `simple_history_reactions_enabled` | Reactions feature enabled (default `1`) |

Additional per-user meta (deleted on uninstall):
- `simple_history_mail_failures_dismissed` (user meta, deleted for all users)

Additional transient options used internally (not in uninstall list):
- `simple_history_email_report_sent_periods` - last few sent-report periods

---

## 5. Database Tables

Two custom tables are created. Names use `$wpdb->prefix`, so for a default install: `wp_simple_history` and `wp_simple_history_contexts`.

### Table: `wp_simple_history` (events table)

Final schema after all migrations (db_version 3+):

```sql
CREATE TABLE {prefix}simple_history (
    id bigint(20) NOT NULL AUTO_INCREMENT,
    date datetime NOT NULL,
    logger varchar(30) DEFAULT NULL,
    level varchar(20) DEFAULT NULL,
    message varchar(255) DEFAULT NULL,
    occasionsID varchar(32) DEFAULT NULL,
    initiator varchar(16) DEFAULT NULL,
    PRIMARY KEY  (id),
    KEY date (date),
    KEY loggerdate (logger, date)
) {$charset_collate};
```

Columns:
- `id` - bigint(20), auto-increment primary key
- `date` - datetime NOT NULL, when the event was logged
- `logger` - varchar(30), logger slug (e.g. `SimpleUserLogger`)
- `level` - varchar(20), PSR-3 log level (emergency/alert/critical/error/warning/notice/info/debug)
- `message` - varchar(255), message key or message string
- `occasionsID` - varchar(32), MD5 hash used to group repeated events
- `initiator` - varchar(16), one of: `wp_user`, `web_user`, `wp_cli`, `wp`, `other`

### Table: `wp_simple_history_contexts` (key-value metadata)

```sql
CREATE TABLE IF NOT EXISTS {prefix}simple_history_contexts (
    context_id bigint(20) unsigned NOT NULL AUTO_INCREMENT,
    history_id bigint(20) unsigned NOT NULL,
    `key` varchar(255) DEFAULT NULL,
    value longtext,
    PRIMARY KEY  (context_id),
    KEY history_id (history_id),
    KEY `key` (`key`(191))
) {$charset_collate};
```

Columns:
- `context_id` - bigint(20) unsigned, auto-increment primary key
- `history_id` - bigint(20) unsigned, foreign key to `simple_history.id`
- `key` - varchar(255), context key name
- `value` - longtext, context value (arbitrary string, often JSON or plain text)

The index on `key` uses a prefix of 191 characters (`floor(767/4)`) for utf8mb4 InnoDB compatibility.

### Migration steps

All run sequentially on `after_setup_theme` at priority 5, via `Setup_Database::run_setup_steps()`:

| Step | db_version transition | What it does |
|---|---|---|
| 1 | 0 to 1 | Creates `simple_history` table with `id` + `date`. Sets `auto_backfill_pending`, welcome message pending, `first_purge_notice` pending on fresh installs. |
| 2 | 1 to 2 | Sets defaults for `simple_history_show_as_page` (1) and `simple_history_show_on_dashboard` (1). |
| 3 | 2 to 3 | Adds columns `logger`, `level`, `message`, `occasionsID`, `initiator` and indexes. Creates `simple_history_contexts` table. Updates old rows to have `logger = 'SimpleLogger'`, `level = 'info'`. |
| 4 | 3 to 4 | Modifies old columns (`action`, `object_type`, `object_subtype`, `user_id`, `object_id`, `object_name`) to allow NULL for WP 4.1+ STRICT_ALL_TABLES. |
| 5 | 4 to 5 | Sets defaults for `simple_history_detective_mode_enabled` (0) and `simple_history_experimental_features_enabled` (0) with autoload=true. |
| 6 | 5 to 6 | Sets default for `simple_history_show_in_admin_bar` to 1 (autoload=true). |
| 7 | 6 to 7 | Sets `simple_history_install_date_gmt` to current GMT datetime (autoload=false). |
| 8 | 7 to 8 | Ensures `simple_history_welcome_message_seen` option exists (set to `seen` for upgrades). |
| 9 | 8 to 9 | Sets `simple_history_retention_days`: 30 for fresh installs, 60 for existing (autoload=true). |
| 10 | 9 to 10 | Initializes options with defaults for autoloading: `simple_history_pager_size` (20), `simple_history_pager_size_dashboard` (5), `simple_history_menu_page_location` (`top`), `simple_history_enable_rss_feed` (0 or 1 based on RSS secret), `simple_history_reactions_enabled` (`1`), `simple_history_auto_backfill_pending` (0). |

---

## 6. Hooks Inventory

### Loggers

Each logger registers its hooks in its `loaded()` method. Hook priority is 10 and accepted args as stated unless otherwise noted.

#### Available_Updates_Logger (`AvailableUpdatesLogger`)
File: `loggers/class-available-updates-logger.php`

| Hook type | Hook name | Priority | Args | Purpose |
|---|---|---|---|---|
| action | `set_site_transient_update_core` | 10 | 1 | Detect new WP core version available |
| action | `set_site_transient_update_plugins` | 10 | 1 | Detect plugin updates available |
| action | `set_site_transient_update_themes` | 10 | 1 | Detect theme updates available |

Messages: `plugin_update_available`, `wp_core_update_available`, `theme_update_available`

#### Categories_Logger (`SimpleCategoriesLogger`)
File: `loggers/class-categories-logger.php`

| Hook type | Hook name | Priority | Args | Purpose |
|---|---|---|---|---|
| action | `created_term` | 10 | 3 | Term created |
| action | `delete_term` | 10 | 4 | Term deleted |
| action | `wp_update_term_parent` | 10 | 5 | Term parent changed |

Messages: `created_term`, `edited_term`, `deleted_term`

#### Comments_Logger (`SimpleCommentsLogger`)
File: `loggers/class-comments-logger.php`

| Hook type | Hook name | Priority | Args | Purpose |
|---|---|---|---|---|
| action | `comment_post` | 10 | 2 | New comment posted |
| action | `wp_set_comment_status` | 10 | 2 | Comment status changed |
| action | `untrashed_comment` | 10 | 1 | Comment restored from trash |
| action | `delete_comment` | 10 | 1 | Comment deleted |
| action | `edit_comment` | 10 | 1 | Comment edited |
| filter | `simple_history/log_query_inner_where` | 10 | - | Modifies log query WHERE for comments |
| filter | `simple_history/quick_stats_where` | 10 | - | Modifies quick stats WHERE for comments |

Messages: `comment_added`, `comment_status_approve`, `comment_status_hold`, `comment_status_spam`, `comment_status_trash`, `comment_untrashed`, `comment_deleted`, `comment_edited`

#### Connectors_Logger (`ConnectorsLogger`)
File: `loggers/class-connectors-logger.php`

| Hook type | Hook name | Priority | Args | Purpose |
|---|---|---|---|---|
| action | `init` | 30 | - | Register connector hooks |
| action | `added_option` | 10 | 2 | Option added (connector API keys) |
| action | `updated_option` | 10 | 3 | Option updated |
| action | `delete_option` | 10 | - | Capture value before delete |
| action | `deleted_option` | 10 | - | Option deleted |

Messages: `connector_api_key_added`, `connector_api_key_removed`

#### Core_Files_Logger (`CoreFilesLogger`)
File: `loggers/class-core-files-logger.php`

| Hook type | Hook name | Priority | Args | Purpose |
|---|---|---|---|---|
| action | `init` | 10 | - | Set up cron for integrity check |
| action | `simple_history/core_files_integrity_check` | 10 | - | Run integrity check (cron) |

Messages: `core_files_modified`, `core_files_restored`

#### Core_Updates_Logger (`SimpleCoreUpdatesLogger`)
File: `loggers/class-core-updates-logger.php`

| Hook type | Hook name | Priority | Args | Purpose |
|---|---|---|---|---|
| action | `pre_auto_update` | 10 | - | Before auto-update |
| action | `automatic_updates_complete` | 10 | - | Auto-updates finished |
| action | `_core_updated_successfully` | 10 | - | Manual core update done |
| action | `update_feedback` | 10 | - | Update feedback |
| action | `load-update-core.php` | 10 | - | Handle major auto-update setting |
| filter | `auto_core_update_send_email` | 10 | 4 | Intercept update email |

Messages: `core_updated`, `core_auto_updated`, `core_major_auto_updates_setting_enabled`, `core_major_auto_updates_setting_disabled`

#### Custom_Entry_Logger (`CustomEntryLogger`)
File: `loggers/class-custom-entry-logger.php`

No hooks registered. Provides a way for other code to log arbitrary messages via REST API POST to `/simple-history/v1/events`.

#### Export_Logger (`SimpleExportLogger`)
File: `loggers/class-export-logger.php`

| Hook type | Hook name | Priority | Args | Purpose |
|---|---|---|---|---|
| action | `export_wp` | 10 | 1 | WordPress export run |

Messages: `created_export`

#### File_Edits_Logger (`FileEditsLogger`)
File: `loggers/class-file-edits-logger.php`

| Hook type | Hook name | Priority | Args | Purpose |
|---|---|---|---|---|
| action | `wp_ajax_edit-theme-plugin-file` | 0 | - | File edited in theme/plugin editor |

Messages: `plugin_file_edited`, `theme_file_edited`

#### Mail_Failure_Logger (`MailFailureLogger`)
File: `loggers/class-mail-failure-logger.php`

| Hook type | Hook name | Priority | Args | Purpose |
|---|---|---|---|---|
| action | `wp_mail_failed` | 10 | - | Email send failed |
| action | `simple_history/mail_failure_logger/write_summary` | 10 | - | Cron: write failure summary |
| action | `shutdown` | 10 | - | Save failure window |
| action | `shutdown` | 10 | - | Save failure volume |
| filter | `wp_mail` | 10 | - | Capture outgoing mail for tracking |

Messages: `mail_send_failed`, `mail_send_failures_skipped`

#### Media_Logger (`SimpleMediaLogger`)
File: `loggers/class-media-logger.php`

| Hook type | Hook name | Priority | Args | Purpose |
|---|---|---|---|---|
| action | `add_attachment` | 10 | - | Attachment uploaded |
| action | `attachment_updated` | 10 | 3 | Attachment metadata updated |
| action | `delete_attachment` | 10 | - | Attachment deleted |
| action | `xmlrpc_call_success_mw_newMediaObject` | 10 | 2 | Media uploaded via XMLRPC |
| action | `load-post.php` | 10 | - | Store alt text before edit |
| action | `rest_after_insert_attachment` | 10 | 3 | Attachment inserted via REST |
| action | `updated_post_meta` | 10 | 4 | Post meta updated (alt text tracking) |
| action | `shutdown` | 10 | - | Log pending alt text changes |
| filter | `simple_history/rss_item_link` | 10 | 2 | RSS link for media events |
| filter | `wp_save_image_editor_file` | 10 | 5 | Image edited in editor |
| filter | `update_post_metadata` | 10 | 5 | Capture alt text changes |
| filter | `rest_pre_insert_attachment` | 10 | 2 | Capture alt text on REST insert |

Messages: `attachment_created`, `attachment_deleted`, `attachment_updated`, `attachment_image_edited`

#### Menu_Logger (`SimpleMenuLogger`)
File: `loggers/class-menu-logger.php`

| Hook type | Hook name | Priority | Args | Purpose |
|---|---|---|---|---|
| action | `load-nav-menus.php` | 10 | - | Detect menu deletion |
| action | `wp_create_nav_menu` | 10 | 2 | Menu created |
| action | `load-nav-menus.php` | 10 | - | Detect menu update |
| action | `load-nav-menus.php` | 10 | - | Detect menu location update |
| action | `pre_delete_term` | 10 | 2 | Capture menu name before delete |
| action | `wp_delete_nav_menu` | 10 | 1 | Menu deleted |
| action | `wp_update_nav_menu_item` | 10 | 3 | Menu item updated (non-admin) |
| action | `updated_option` | 10 | 3 | Detect nav menu location changes |
| filter | `simple_history/categories_logger/skip_taxonomies` | 10 | - | Skip nav_menu taxonomy in categories logger |

Messages: `created_menu`, `deleted_menu`, `edited_menu`, `menu_locations_updated`

#### Notes_Logger (`NotesLogger`)
File: `loggers/class-notes-logger.php`

| Hook type | Hook name | Priority | Args | Purpose |
|---|---|---|---|---|
| action | `wp_insert_comment` | 10 | 2 | Note comment inserted |
| action | `edit_comment` | 10 | 1 | Note edited |
| action | `updated_comment_meta` | 10 | 4 | Note meta updated |
| action | `added_comment_meta` | 10 | 4 | Note meta added |
| action | `delete_comment` | 10 | 2 | Note deleted |
| action | `trash_comment` | 10 | 2 | Note trashed |

Messages: `note_added`, `note_edited`, `note_deleted`, `note_resolved`, `note_reopened`

#### Options_Logger (`SimpleOptionsLogger`)
File: `loggers/class-options-logger.php`

| Hook type | Hook name | Priority | Args | Purpose |
|---|---|---|---|---|
| action | `updated_option` | 10 | 3 | Option updated |
| action | `add_option_new_admin_email` | 20 | 2 | New admin email requested |
| action | `update_option_new_admin_email` | 20 | 2 | New admin email requested (update) |
| action | `update_option_admin_email` | 10 | 2 | Admin email updated |
| action | `delete_option` | 10 | - | Option deleted |
| action | `add_site_option_new_admin_email` | 20 | 2 | Network new admin email requested |
| action | `update_site_option_new_admin_email` | 20 | 2 | Network new admin email requested |
| action | `update_site_option_admin_email` | 10 | 3 | Network admin email updated |
| action | `pre_delete_site_option_new_admin_email` | 10 | - | Network new admin email deleted |
| filter | `rest_request_before_callbacks` | 10 | 3 | Capture pre-REST options state |
| filter | `rest_request_after_callbacks` | 10 | 3 | Detect REST option changes |

Messages: `option_updated`, `option_deleted`, `admin_email_change_requested`, `admin_email_changed`

#### Plugin_ACF_Logger (`Plugin_ACF`)
File: `loggers/class-plugin-acf-logger.php`

| Hook type | Hook name | Priority | Args | Purpose |
|---|---|---|---|---|
| action | `transition_post_status` | 5 | 3 | Capture ACF field group status |
| action | `admin_action_editpost` | 10 | - | ACF field group edit |
| action | `acf/save_post` | 50 | - | ACF post save |
| action | `simple_history/log/inserted` | 10 | 3 | Post-log hook for ACF context |
| filter | `simple_history/post_logger/skip_posttypes` | 10 | - | Remove ACF types from post logger |
| filter | `wp_insert_post_data` | 10 | 2 | Capture ACF post data |
| filter | `simple_history/post_logger/post_updated/context` | 10 | 2 | Add ACF context to post update |
| filter | `simple_history/post_logger/post_updated/diff_table_output` | 10 | 2 | ACF field group diff |
| filter | `simple_history/post_logger/meta_keys_to_ignore` | 10 | 4 | Ignore ACF meta keys |
| filter | `simple_history/post_logger/post_updated/ok_to_log` | 10 | 4 | Prevent double-logging |

Messages: ACF field group save/update events (delegated to post logger context)

#### Plugin_Beaver_Builder_Logger (`Plugin_BeaverBuilder`)
File: `loggers/class-plugin-beaver-builder-logger.php`

| Hook type | Hook name | Priority | Args | Purpose |
|---|---|---|---|---|
| action | (Beaver Builder hooks) | 10 | - | Various BB save events |

Messages: `admin_saved`, `draft_saved`, `layout_saved`, `template_saved`

#### Plugin_Duplicate_Post_Logger (`Plugin_DuplicatePost`)
File: `loggers/class-plugin-duplicate-post-logger.php`

| Hook type | Hook name | Priority | Args | Purpose |
|---|---|---|---|---|
| action | `duplicate_post_after_duplicated` | 100 | 4 | Post duplicated |

Messages: `post_duplicated`

#### Plugin_Enable_Media_Replace_Logger (`PluginEnableMediaReplaceLogger`)
File: `loggers/class-plugin-enable-media-replace-logger.php`

| Hook type | Hook name | Priority | Args | Purpose |
|---|---|---|---|---|
| action | `load-media_page_enable-media-replace/enable-media-replace` | 10 | 1 | Media replacement detected |

Messages: `media_replaced`

#### Plugin_Jetpack_Logger (`SH_Jetpack_Logger`)
File: `loggers/class-plugin-jetpack-logger.php`

| Hook type | Hook name | Priority | Args | Purpose |
|---|---|---|---|---|
| action | `jetpack_activate_module` | 10 | 2 | Jetpack module activated |
| action | `jetpack_deactivate_module` | 10 | 2 | Jetpack module deactivated |

Messages: `module_activated`, `module_deactivated`

#### Plugin_Limit_Login_Attempts_Logger (`Plugin_LimitLoginAttempts`)
File: `loggers/class-plugin-limit-login-attempts-logger.php`

| Hook type | Hook name | Priority | Args | Purpose |
|---|---|---|---|---|
| action | `load-settings_page_limit-login-attempts` | 10 | 1 | LLA settings page loaded |
| filter | `pre_option_limit_login_lockouts_total` | 10 | 1 | Capture lockout total |

Messages: `cleared_current_lockouts`, `cleared_ip_log`, `reseted_lockout_count`

#### Plugin_Logger (`SimplePluginLogger`)
File: `loggers/class-plugin-logger.php`

| Hook type | Hook name | Priority | Args | Purpose |
|---|---|---|---|---|
| action | `activated_plugin` | 10 | 2 | Plugin activated |
| action | `deactivated_plugin` | 10 | 1 | Plugin deactivated |
| action | `upgrader_process_complete` | 10 | 2 | Plugin install/update |
| action | `automatic_updates_complete` | 10 | 1 | Auto-updates complete |
| action | `wp_ajax_SimplePluginLogger_GetGitHubPluginInfo` | 10 | - | AJAX: get GitHub plugin info |
| action | `load-plugins.php` | 10 | - | Plugins page loaded |
| action | `wp_ajax_toggle-auto-updates` | 1 | 1 | Auto-update toggled |
| action | `delete_plugin` | 10 | 1 | Before plugin deletion |
| action | `deleted_plugin` | 10 | 2 | After plugin deletion |
| action | `shutdown` | 10 | - | Log failed single-plugin updates |
| filter | `upgrader_pre_install` | 10 | 2 | Save versions before update |
| filter | `upgrader_install_package_result` | 10 | 2 | Capture install result |
| filter | `upgrader_pre_download` | 10 | 4 | Track download |
| filter | `gettext` | 10 | 3 | Detect plugin error deactivation reason |
| filter | `gettext` | 10 | 3 | Detect other plugin text |

Messages: `plugin_activated`, `plugin_deactivated`, `plugin_installed`, `plugin_deleted`, `plugin_updated`, `plugin_update_failed`, `plugin_auto_updates_enabled`, `plugin_auto_updates_disabled`, `plugin_update_fatal_error`, `plugin_update_rolled_back`, `plugin_update_rollback_failed`

#### Plugin_Redirection_Logger (`Plugin_Redirection`)
File: `loggers/class-plugin-redirection-logger.php`

| Hook type | Hook name | Priority | Args | Purpose |
|---|---|---|---|---|
| filter | `rest_request_before_callbacks` | 10 | 3 | Capture pre-REST Redirection state |
| filter | `rest_request_after_callbacks` | 10 | 3 | Detect Redirection option changes |

Messages: `redirection_options_saved`, `redirection_options_saved_count`, `redirection_redirection_added`

#### Plugin_Two_Factor_Logger (`PluginTwoFactorLogger`)
File: `loggers/class-plugin-two-factor-logger.php`

| Hook type | Hook name | Priority | Args | Purpose |
|---|---|---|---|---|
| action | `two_factor_user_authenticated` | 10 | 2 | 2FA login succeeded |
| filter | `simple_history/user_logger/two_factor_login` | 20 | - | Extend user logger 2FA data |
| filter | `simple_history/user_logger/login_pending_second_factor` | 10 | 2 | Extend user logger pending 2FA |

Messages: (extends user logger messages for two-factor events)

#### Plugin_User_Switching_Logger (`PluginUserSwitchingLogger`)
File: `loggers/class-plugin-user-switching-logger.php`

| Hook type | Hook name | Priority | Args | Purpose |
|---|---|---|---|---|
| action | `switch_to_user` | 10 | 2 | Switched to user |
| action | `switch_back_user` | 10 | 2 | Switched back |
| action | `switch_off_user` | 10 | 1 | Switched off |

Messages: `switched_to_user`, `switched_back_user`, `switched_off`

#### Plugin_Wordfence_Logger (`PluginWordfenceLogger`)
File: `loggers/class-plugin-wordfence-logger.php`

| Hook type | Hook name | Priority | Args | Purpose |
|---|---|---|---|---|
| action | `wordfence_ls_passkey_login_succeeded` | 10 | 1 | Wordfence passkey login |
| filter | `authenticate` | PHP_INT_MAX | 1 | Capture Wordfence authentication |
| filter | `simple_history/user_logger/two_factor_login` | 10 | 2 | Extend 2FA data |

Messages: (extends user logger messages for Wordfence events)

#### Plugin_WP_AI_Logger (`PluginWPAILogger`)
File: `loggers/class-plugin-wp-ai-logger.php`

| Hook type | Hook name | Priority | Args | Purpose |
|---|---|---|---|---|
| action | `added_option` | 10 | 2 | WP AI option added |
| action | `updated_option` | 10 | 3 | WP AI option updated |

Messages: `ai_feature_enabled`, `ai_feature_disabled`, `ai_features_global_enabled`, `ai_features_global_disabled`, `ai_feature_model_changed`, `ai_feature_setting_changed`

#### Plugin_WP_Crontrol_Logger (`PluginWPCrontrolLogger`)
File: `loggers/class-plugin-wp-crontrol-logger.php`

| Hook type | Hook name | Priority | Args | Purpose |
|---|---|---|---|---|
| action | `crontrol/added_new_event` | 10 | - | Cron event added |
| action | `crontrol/added_new_php_event` | 10 | - | PHP cron event added |
| action | `crontrol/ran_event` | 10 | - | Cron event ran |
| action | `crontrol/deleted_event` | 10 | - | Cron event deleted |
| action | `crontrol/deleted_all_with_hook` | 10 | 2 | All events with hook deleted |
| action | `crontrol/paused_hook` | 10 | - | Cron hook paused |
| action | `crontrol/resumed_hook` | 10 | - | Cron hook resumed |
| action | `crontrol/edited_event` | 10 | 2 | Cron event edited |
| action | `crontrol/edited_php_event` | 10 | 2 | PHP cron event edited |
| action | `crontrol/added_new_schedule` | 10 | 3 | Schedule added |
| action | `crontrol/deleted_schedule` | 10 | - | Schedule deleted |

Messages: `event_added`, `event_ran`, `event_deleted`, `all_events_deleted`, `hook_paused`, `hook_resumed`, `event_edited`, `schedule_added`, `schedule_deleted`

#### Post_Logger (`SimplePostLogger`)
File: `loggers/class-post-logger.php`

| Hook type | Hook name | Priority | Args | Purpose |
|---|---|---|---|---|
| action | `admin_action_editpost` | 10 | - | Save previous post state |
| action | `wp_ajax_inline-save` | 0 | - | Quick-edit save state |
| action | `admin_action_edit` | 10 | - | Edit form loaded |
| action | `transition_post_status` | 10 | 3 | Post status changed |
| action | `transition_post_status` | 10 | 3 | Scheduled post handling |
| action | `delete_post` | 10 | - | Post deleted permanently |
| action | `untrash_post` | 10 | - | Post restored from trash |
| action | `init` | 99 | - | Register REST hooks per post type |
| action | `pre_post_update` | 10 | 1 | Before post update |
| action | `wp_after_insert_post` | 10 | 4 | After post inserted/updated |
| action | `admin_action_editpost` | 10 | - | Meta box loader save state |
| action | `wp_after_insert_post` | 10 | 4 | Meta box loader post save |
| action | `update_option_page_on_front` | 10 | 2 | Front page changed |
| action | `update_option_page_for_posts` | 10 | 2 | Posts page changed |
| action | `_wp_put_post_revision` | 1 | 2 | Post revision created |
| action | `rest_after_insert_{post_type}` | 10 | 3 | REST post insert (per type) |
| action | `rest_delete_{post_type}` | 10 | 3 | REST post delete (per type) |
| action | `xmlrpc_call_success_blogger_newPost` | 10 | 2 | XMLRPC new post |
| action | `xmlrpc_call_success_mw_newPost` | 10 | 2 | XMLRPC new post |
| action | `xmlrpc_call_success_blogger_editPost` | 10 | 2 | XMLRPC edit post |
| action | `xmlrpc_call_success_mw_editPost` | 10 | 2 | XMLRPC edit post |
| action | `xmlrpc_call_success_blogger_deletePost` | 10 | 2 | XMLRPC delete post |
| action | `xmlrpc_call_success_wp_deletePage` | 10 | 2 | XMLRPC delete page |
| action | `xmlrpc_call` | 10 | 1 | XMLRPC call |
| filter | `simple_history/rss_item_link` | 10 | 2 | RSS link for post events |
| filter | `rest_pre_insert_{post_type}` | 10 | 2 | Capture pre-REST post state (per type) |

Messages: `post_created`, `post_updated`, `post_deleted`, `post_trashed`, `post_restored`

#### Privacy_Logger (`SH_Privacy_Logger`)
File: `loggers/class-privacy-logger.php`

| Hook type | Hook name | Priority | Args | Purpose |
|---|---|---|---|---|
| action | `load-options-privacy.php` | 10 | - | Privacy options page loaded |
| action | `update_option_wp_page_for_privacy_policy` | 10 | 3 | Privacy policy page changed |
| action | `add_option_wp_page_for_privacy_policy` | 10 | 2 | Privacy policy page set |
| action | `load-export-personal-data.php` | 10 | - | Export personal data page |
| action | `save_post_user_request` | 10 | 3 | Personal data request |
| action | `user_request_action_confirmed` | 10 | 1 | User confirmed their request |
| action | `load-erase-personal-data.php` | 10 | - | Erase personal data page |
| action | `wp_privacy_personal_data_export_file_created` | 10 | 5 | Export file created |
| action | `wp_privacy_personal_data_erased` | 10 | 1 | Data erased |
| action | `before_delete_post` | 10 | 1 | Before delete on personal data page |
| action | `admin_action_complete` | 10 | 1 | Request completed |
| action | `before_delete_post` | 10 | 1 | Before delete on remove personal data page |
| action | `update_option_{option_name}` | 10 | 3 | Privacy page option updated (dynamic) |
| filter | `simple_history/post_logger/skip_posttypes` | 10 | - | Skip user_request from post logger |

Messages: `privacy_policy_page_created`, `privacy_policy_page_set`, `export_personal_data_sent`, `erase_personal_data_done`

#### Role_Capability_Logger (`SimpleRoleCapabilityLogger`)
File: `loggers/class-role-capability-logger.php`

| Hook type | Hook name | Priority | Args | Purpose |
|---|---|---|---|---|
| action | `update_option_{$role_key}` | 10 | 2 | Roles option updated |
| action | `activate_plugin` | 10 | - | Plugin activation start |
| action | `deactivate_plugin` | 10 | - | Plugin deactivation start |
| action | `activated_plugin` | 10 | - | Plugin activation end |
| action | `deactivated_plugin` | 10 | - | Plugin deactivation end |
| action | `shutdown` | 10 | - | Log role changes |

Messages: `role_added`, `role_updated`, `role_removed`, `role_capabilities_changed`

#### Simple_History_Logger (no slug, internal)
File: `loggers/class-simple-history-logger.php`

| Hook type | Hook name | Priority | Args | Purpose |
|---|---|---|---|---|
| action | `load-options.php` | 10 | - | Options page load |
| action | `simple_history/rss_feed/secret_updated` | 10 | - | RSS secret regenerated |
| action | `simple_history/settings/log_cleared` | 10 | - | Log cleared |
| action | `simple_history/db/purge_done` | 10 | 2 | Database purged |
| action | `simple_history/backfill/completed` | 10 | - | Backfill completed |
| action | `simple_history/channel/auto_disabled` | 10 | 2 | Channel auto-disabled |
| action | `updated_option` | 10 | 3 | Tracked option updated |
| action | `added_option` | 10 | 2 | Tracked option added |
| action | `delete_option` | 10 | - | Tracked option pre-delete |
| action | `deleted_option` | 10 | 1 | Tracked option deleted |
| action | `shutdown` | 10 | - | Commit settings changes |
| filter | `wp_redirect` | 10 | 2 | Log forwarding settings saved |

Messages: `modified_settings`, `cleared_log`, `regenerated_rss_feed_secret`, `log_forwarding_settings_updated`, `channel_auto_disabled`, `events_db_purged`

#### Site_Editor_Logger (`SiteEditorLogger`)
File: `loggers/class-site-editor-logger.php`

| Hook type | Hook name | Priority | Args | Purpose |
|---|---|---|---|---|
| action | `rest_after_insert_{post_type}` | 10 | 3 | Site editor post type REST insert |
| action | `save_post_{post_type}` | 10 | 3 | Site editor post saved |
| action | `trashed_post` | 10 | - | Site editor post trashed |
| action | `untrash_post` | 10 | - | Before untrash |
| action | `untrashed_post` | 10 | - | After untrash |
| action | `before_delete_post` | 10 | 2 | Before delete |
| action | `delete_post` | 10 | 2 | After delete |
| filter | `simple_history/post_logger/skip_posttypes` | 10 | - | Skip site editor types from post logger |
| filter | `simple_history/categories_logger/skip_taxonomies` | 10 | - | Skip site editor taxonomies |
| filter | `rest_pre_dispatch` | 10 | - | Capture REST pre-dispatch state |
| filter | `rest_post_dispatch` | 10 | - | Detect REST changes |

Handles: `wp_template`, `wp_template_part`, `wp_global_styles`, `wp_navigation`, `wp_font_family`, `wp_font_face`

Messages: `template_created`, `template_updated`, `template_deleted`, `template_part_created`, `template_part_updated`, `font_face_created`, `font_face_deleted`

#### Site_Health_Logger (`SiteHealthLogger`)
File: `loggers/class-site-health-logger.php`

| Hook type | Hook name | Priority | Args | Purpose |
|---|---|---|---|---|
| filter | `site_status_test_result` | 10 | - | Site health test completed |

Messages: `site_health_test_passed`, `site_health_test_recommended`, `site_health_test_critical`

#### Theme_Logger (`SimpleThemeLogger`)
File: `loggers/class-theme-logger.php`

| Hook type | Hook name | Priority | Args | Purpose |
|---|---|---|---|---|
| action | `switch_theme` | 10 | 3 | Theme switched |
| action | `customize_save` | 10 | - | Customizer saved |
| action | `sidebar_admin_setup` | 10 | - | Widget deleted |
| action | `sidebar_admin_setup` | 10 | - | Widget added |
| action | `update_option_sidebars_widgets` | 10 | 3 | Sidebar widgets updated (non-admin) |
| action | `load-appearance_page_custom-background` | 10 | - | Custom background changed |
| action | `upgrader_process_complete` | 10 | 2 | Theme install |
| action | `upgrader_process_complete` | 10 | 2 | Theme update |
| action | `delete_theme` | 10 | 1 | Before theme delete |
| action | `deleted_theme` | 10 | 2 | After theme delete |
| filter | `widget_update_callback` | 10 | 4 | Widget updated |
| filter | `upgrader_install_package_result` | 10 | 2 | Install package result |
| filter | `upgrader_pre_install` | 10 | 2 | Save versions before update |
| filter | `simple_history/post_logger/skip_posttypes` | 10 | - | Skip customize_changeset from post logger |

Messages: `theme_switched`, `theme_installed`, `theme_deleted`, `theme_updated`, `theme_update_failed`, `theme_downgraded`, `theme_reinstalled`, `appearance_customized`, `widget_removed`, `widget_added`, `widget_order_changed`, `widget_edited`, `custom_background_changed`

#### Translations_Logger (`SH_Translations_Logger`)
File: `loggers/class-translations-logger.php`

| Hook type | Hook name | Priority | Args | Purpose |
|---|---|---|---|---|
| action | `upgrader_process_complete` | 10 | 2 | Translation updated |

Messages: `translations_updated`

#### User_Logger (`SimpleUserLogger`)
File: `loggers/class-user-logger.php`

| Hook type | Hook name | Priority | Args | Purpose |
|---|---|---|---|---|
| action | `wp_login` | 1 | 2 | Successful login |
| action | `wp_logout` | 10 | 1 | User logged out |
| action | `wp_authenticate_user` | 10 | 2 | User authentication |
| action | `wp_login_failed` | 10 | 2 | Login failed |
| action | `user_register` | 10 | 2 | User registered |
| action | `delete_user` | 10 | 2 | User deleted |
| action | `wp_ajax_destroy-sessions` | 0 | - | Sessions destroyed |
| action | `validate_password_reset` | 10 | 2 | Password reset validated |
| action | `retrieve_password_message` | 10 | 4 | Password reset email |
| action | `profile_update` | 50 | 1 | Profile updated |
| action | `set_user_role` | 10 | 3 | User role set from admin overview |
| action | `rest_after_insert_user` | 10 | 1 | User updated via REST |
| action | `shutdown` | 10 | - | Log role change events |
| action | `login_form_confirm_admin_email` | 10 | - | Admin email confirmation page |
| action | `wp_create_application_password` | 10 | 4 | Application password created |
| action | `wp_delete_application_password` | 10 | 2 | Application password deleted |
| action | `application_password_failed_authentication` | 10 | 1 | App password auth failed |
| action | `admin_page_access_denied` | 10 | - | Admin page access denied |
| action | `add_user_role` | 10 | 2 | WP-CLI role added |
| action | `remove_user_role` | 10 | 2 | WP-CLI role removed |
| filter | `authenticate` | 30 | 3 | Authentication filter |
| filter | `wp_pre_insert_user_data` | 10 | 4 | Collect user data before insert |

Messages: `user_logged_in`, `user_logged_out`, `user_login_failed`, `user_unknown_logged_in`, `user_unknown_login_failed`, `user_created`, `user_deleted`, `user_session_destroy_others`, `user_session_destroy_everywhere`, `user_password_reseted`, `user_requested_password_reset_link`, `user_updated_profile`, `user_role_added`, `user_role_removed`, `user_two_factor_login_failed`, `user_admin_email_confirm_correct_clicked`, `user_application_password_login_failed`, `user_application_password_unknown_login_failed`

### Services hooks summary

| Service | Key hooks registered |
|---|---|
| `Abilities_Service` | `simple_history/settings_page/general_section_output` (action), `wp_abilities_api_categories_init` (action), `wp_abilities_api_init` (action) |
| `Action_Scheduler_Tracker` | `action_scheduler_before_execute`, `action_scheduler_after_execute`, `action_scheduler_failed_execution`, `action_scheduler_failed_validation`, `action_scheduler_execution_ignored`, `action_scheduler_canceled_corrupted_action`, `action_scheduler_after_process_queue` |
| `AddOns_Licences` | `simple_history/loggers/instantiated` (action) |
| `Admin_Page_Premium_Promo` | `admin_menu` (action, priority 50) |
| `Admin_Pages` | `admin_menu` (action), `admin_page_access_denied` (action) |
| `AI_Initiator_Detector` | `simple_history/log_insert_context` (filter) |
| `Alerts_Settings_Page_Teaser` | `admin_menu` (action, priority 15) |
| `Auto_Backfill_Service` | `admin_init` (action) |
| `Channels_Settings_Page` | `init` (action, priority 20), `admin_menu` (action, priority 15 and default) |
| `CLI_Origin_Detector` | `simple_history/log_insert_context` (filter) |
| `Command_Palette` | `enqueue_block_editor_assets` (action) |
| `Dashboard_Widget` | `wp_dashboard_setup` (action) |
| `Dropins_Loader` | `after_setup_theme` (action) |
| `Email_Report_Service` | `admin_menu` (action, priorities 13 and 15), `rest_api_init` (action), `init` (action), `simple_history/email_report` (action), `update_option_simple_history_email_report_enabled` (action), `admin_post_simple_history_email_report_opt_in` (action), `admin_notices` (action), `removable_query_args` (filter) |
| `Experimental_Features_Page` | `admin_menu` (action, priority 100) |
| `Failed_Login_Limit_Service` | `simple_history/log/do_log` (filter, priority 9, twice) |
| `Failed_Logins_Settings_Page_Teaser` | `admin_menu` (action, priority 15) |
| `First_Purge_Notice_Service` | `admin_notices` (action), `wp_ajax_{dismiss_action}` (action), `admin_footer` (action) |
| `History_Insights_Sidebar_Service` | `simple_history/dropin/sidebar/sidebar_html` (action, priority 30), `simple_history/enqueue_admin_scripts` (action) |
| `Import_Handler` | `admin_post_{action}` (action, three actions) |
| `Licences_Settings_Page` | `admin_menu` (action, priority 15 and default) |
| `License_Reminder_Service` | `simple_history/dropin/sidebar/sidebar_html` (action), `admin_init` (action), `wp_ajax_{dismiss_action}` (action), `admin_enqueue_scripts` (action) |
| `Loggers_Loader` | `after_setup_theme` (action) |
| `Mail_Failure_Tracker` | `wp_mail_failed` (action), `shutdown` (action) |
| `Menu_Service` | `admin_menu` (action, priority 100), `current_screen` (action) |
| `Message_Control_Settings_Page_Teaser` | `admin_menu` (action, priority 15) |
| `Network_Menu_Items` | `admin_bar_menu` (action, priority 40, twice) |
| `Notification_Bar` | `simple_history/admin_page/after_header` (action) |
| `Plugin_List_Info` | `plugin_row_meta` (action) |
| `Plugin_List_Link` | `plugin_action_links_simple-history/index.php` (filter) |
| `Post_History_Column` | `admin_init` (action), `admin_head` (action), dynamic per-post-type filters |
| `Post_Row_Actions` | `post_row_actions` (filter), `page_row_actions` (filter) |
| `Privacy_Data_Handler` | `admin_init` (action), `wp_privacy_personal_data_exporters` (filter), `wp_privacy_personal_data_erasers` (filter) |
| `Privacy_Settings_Page` | `admin_menu` (action, priorities 15 and default) |
| `REST_API` | `rest_api_init` (action), `init` (action) |
| `Review_Reminder_Service` | `admin_init` (action), `admin_notices` (action), `wp_ajax_{action}` (action), `admin_enqueue_scripts` (action) |
| `Scripts_And_Templates` | `admin_footer` (action), `admin_enqueue_scripts` (action), `admin_body_class` (filter) |
| `Setup_Database` | `after_setup_theme` (action, priority 5), `simple_history/row_details_output` (filter) |
| `Setup_Log_Filters` | `simple_history_log` and all level variants (actions) |
| `Setup_Pause_Resume_Actions` | `simple_history/pause_logging` (action), `simple_history/resume_logging` (action) |
| `Setup_Purge_DB_Cron` | `after_setup_theme` (action), `simple_history/maybe_purge_db` (action) |
| `Setup_Settings_Page` | `admin_menu` (action, priority 10 twice), `admin_page_access_denied` (action), `admin_init` (action) |
| `Simple_History_Updates` | Various `simple_history/pluginlogger/plugin_updated_details/simple-history/{version}` filters |
| `Start_Page_Service` | `personal_options` (action), `personal_options_update` (action), `login_redirect` (filter) |
| `Stats_Service` | `admin_menu` (action), `simple_history/enqueue_admin_scripts` (action), `simple_history/stats/output_page_contents` (action) |
| `Status_Box_Service` | `simple_history/admin_page/title_group_end` (action) |
| `Stealth_Mode` | `init` (action), `rest_endpoints` (filter), `rest_index` (filter), `rest_pre_dispatch` (filter), `rest_request_after_callbacks` (filter), plus `simple_history/show_*` and `simple_history/add_admin_bar_*` filters |
| `Tips_Service` | `simple_history/dropin/sidebar/sidebar_html` (action, priority 40), `simple_history/enqueue_admin_scripts` (action, priority 20) |
| `Welcome_Message_Service` | `admin_init` (action), `admin_notices` (action) |
| `Whats_New_Service` | `simple_history/history_page/before_gui` (action), `simple_history/dropin/sidebar/sidebar_html` (action, priority 5), `wp_ajax_{action}` (action), `admin_enqueue_scripts` (action) |

---

## 7. REST API Inventory

All routes are under namespace `simple-history/v1`. Base URL: `/wp-json/simple-history/v1/`.

### Events controller (`WP_REST_Events_Controller`)

| Method | Path | Permission | Description |
|---|---|---|---|
| GET | `/events` | `Helpers::current_user_can_view_history()` | List events with filtering/pagination |
| POST | `/events` | `manage_options` | Create a custom log event |
| GET | `/events/aggregate` | `current_user_can_view_history` | Aggregated event counts per time bucket |
| GET | `/events/has-updates` | `current_user_can_view_history` | Check if new events exist since last check |
| GET | `/events/{id}` | `current_user_can_view_history` | Get single event |
| POST | `/events/{id}/stick` | `manage_options` | Stick (pin) an event |
| POST | `/events/{id}/unstick` | `manage_options` | Unstick (unpin) an event |
| POST | `/events/{id}/react` | `current_user_can_view_history` | Add reaction (emoji) to event |
| POST | `/events/{id}/unreact` | `current_user_can_view_history` | Remove reaction from event |
| GET | `/backfill-status` | `current_user_can_view_history` | Get status of data backfill |

GET `/events` collection params: `page`, `per_page`, `date_from`, `date_to`, `loggers`, `levels`, `search`, `user_ids`, `user_roles`, `initiators`, `max_id`, `since_id`.

POST `/events` args: `message` (required, string), `note` (string), `level` (string enum, default `info`), `date` (string, date-time format).

### Search options controller (`WP_REST_SearchOptions_Controller`)

| Method | Path | Permission | Description |
|---|---|---|---|
| GET | `/search-options` | `current_user_can_view_history` | Returns all loggers, levels, users for search UI |
| GET | `/search-user` | `manage_options` | Search users by query string (`?q=`) |

### Stats controller (`WP_REST_Stats_Controller`)

All stats endpoints require `manage_options`.

| Method | Path | Description |
|---|---|---|
| GET | `/stats/summary` | Overall event count summary |
| GET | `/stats/users` | Events per user |
| GET | `/stats/content` | Events per content type |
| GET | `/stats/media` | Media-related event stats |
| GET | `/stats/plugins` | Plugin-related event stats |
| GET | `/stats/core` | Core update stats |
| GET | `/stats/peak-days` | Peak activity days of week |
| GET | `/stats/peak-times` | Peak activity hours |
| GET | `/stats/activity-overview` | Activity timeline overview |
| GET | `/stats/notes` | Notes (comments) stats |

### Support info controller (`WP_REST_Support_Info_Controller`)

| Method | Path | Permission | Description |
|---|---|---|---|
| GET | `/support-info` | `manage_options` | System info for support (PHP, WP, plugin versions, table row counts) |
| GET | `/support-info/health-check` | (public) | API connectivity check |

### User card controller (`WP_REST_User_Card_Controller`)

| Method | Path | Permission | Description |
|---|---|---|---|
| GET | `/users/{id}/card` | `current_user_can_view_history` | User identity card data (avatar, name, email, roles, recent activity) |
| GET | `/initiators/{type}/card` | `current_user_can_view_history` | Non-user initiator card data (`wp`, `wp_cli`, `web_user`, `other`) |

### Direct routes (registered in `REST_API` service)

| Method | Path | Permission | Description |
|---|---|---|---|
| POST/PATCH | `/events-view` | `current_user_can_view_history` | Save current user's chosen log view (`detailed`, `compact`, `table`) |
| POST/PATCH | `/sidebar-visibility` | `current_user_can_view_history` | Save which views have sidebar hidden |

### Dev tools controller (`WP_REST_Devtools_Controller`)

Only registered when `SIMPLE_HISTORY_DEV` constant is true.

| Method | Path | Permission | Description |
|---|---|---|---|
| POST | `/dev-tools/toggle-plugin` | `manage_options` | Activate or deactivate a plugin |
| POST | `/dev-tools/toggle-experimental-features` | `manage_options` | Toggle experimental features |
| GET | `/dev-tools/plugin-status` | `manage_options` | Get plugin active/inactive status |

### Email report REST routes (registered in `Email_Report_Service`)

| Method | Path | Permission | Description |
|---|---|---|---|
| POST | `/email-report/send-preview` | `manage_options` | Send preview email to current user |

---

## 8. CSS Files Inventory

All CSS files live in `css/`. Enqueued only on Simple History admin pages (when `Helpers::is_on_our_own_pages()` returns true) unless noted otherwise.

| File | Handle | Purpose | Key classes |
|---|---|---|---|
| `css/styles.css` | `simple_history_styles` | Main stylesheet for all Simple History UI: event log, settings pages, header, navigation, dropins, admin bar quick-view. The largest file (155 KB). | `.SimpleHistoryWrap`, `.sh-PageHeader`, `.sh-PageNav`, `.sh-EventItem`, `.sh-Log-*`, `.SimpleHistoryGuiWrap` |
| `css/icons.css` | `simple_history_icons` | Icon font/SVG classes mapping Material Symbols icon names to SVG backgrounds from `css/icons/`. | `.sh-Icon--*` (one class per icon) |
| `css/utility-classes.css` | `simple_history_utility_styles` | Utility helper classes (spacing, flex, typography helpers). | `.sh-u-*` utilities |
| `css/variables.css` | (no standalone handle, referenced by other CSS) | CSS custom properties (design tokens): colors, spacing, border-radius, font sizes. | `:root { --sh-* }` |
| `css/github-markdown.css` | (no standalone handle) | GitHub-flavored markdown rendering for event detail text. | `.markdown-body` |
| `css/icons.css` | `simple_history_icons` | (same as row 2) | |
| `css/simple-history-stats.css` | `simple_history_stats` | Styles for the History Insights (stats) page: chart containers, stat cards, period selector. Enqueued by `Stats_Service`. | `.sh-StatsPage-*`, `.sh-StatCard-*` |
| `css/simple-history-insights-sidebar.css` | `simple_history_insights_sidebar` | Sidebar widget styles for the insights panel shown on the event log page. Enqueued by `History_Insights_Sidebar_Service`. | `.sh-InsightsSidebar-*` |

There is also CSS enqueued from the build system:
- `build/index-admin-bar.css` - Styles for the admin bar quick-view panel (enqueued by the admin bar dropin).
- `build/index-admin-bar-rtl.css` - RTL version of admin bar styles.

---

## 9. JS Files Inventory

### Legacy/vanilla JS files (`js/` directory)

| File | Handle | Dependencies | Pages loaded | Purpose |
|---|---|---|---|---|
| `js/scripts.js` | `simple_history_script` | `jquery`, `backbone`, `wp-util`, `wp-api-fetch` | All Simple History admin pages | Core admin JS: clear-log confirmation, misc UI interactions. Localized as `simpleHistoryScriptVars`. |
| `js/chart.4.4.8.min.js` | `simple_history_chart` | (none) | History Insights page | Chart.js v4.4.8 library for rendering bar/line charts. |
| `js/simple-history-stats.js` | `simple_history_stats_script` | `wp-api-fetch`, `simple_history_chart` | History Insights page | Fetches stats from REST API and renders Chart.js charts. |
| `js/simple-history-insights-sidebar.js` | `simple_history_insights_sidebar_script` | `wp-api-fetch` | Event log page (sidebar) | Fetches quick-stats and renders the sidebar insight cards. |
| `js/email-promo.js` | `simple_history_email_promo` | `jquery` | Sidebar email promo dropin | Handles the email opt-in button click in the sidebar. |
| `js/help-support-page.js` | `simple_history_help_support` | `wp-api-fetch` | Help & Support page | Fetches and renders the support info panel from the REST API. |
| `js/license-reminder.js` | `simple_history_license_reminder` | `wp-api-fetch` | Event log page (sidebar) | Handles the dismiss click for the license reminder card. |
| `js/review-notice.js` | `simple_history_review_notice` | `jquery` | All admin pages (when notice shows) | Handles the dismiss click for the review reminder notice. |
| `js/whats-new.js` | `simple_history_whats_new` | `wp-api-fetch` | Event log page | Handles what's-new banner dismiss. |

### React/webpack build files (`build/` directory)

| File | Handle | Purpose |
|---|---|---|
| `build/index.js` | `simple_history_wp_scripts` | Main React application. Renders the entire event log UI (list, filters, search, detail panels, reactions, sidebar). Enqueued on all Simple History admin pages. Uses WordPress `@wordpress/*` packages and Gutenberg components. Dependencies resolved from `build/index.asset.php`. Localized as `simpleHistoryReactData`. |
| `build/index-admin-bar.js` | (registered separately by admin bar dropin) | React app for the admin bar quick-view panel. Renders a compact event list in the admin bar dropdown. |
| `build/index-command-palette.js` | (registered by `Command_Palette` service) | React component for the WordPress block editor command palette integration. Adds "View event history" command. |
| `build/272.js`, `build/313.js`, `build/580.js`, `build/600.js`, `build/658.js` | (webpack chunks) | Webpack code-split chunks loaded on demand by the main React app. |

---

## 10. Loggers Inventory

The plugin ships 37 logger PHP files (plus the base `class-logger.php` and `class-simple-logger.php`).

| # | File | Slug | Class | Core/Third-party | What it logs |
|---|---|---|---|---|---|
| 1 | `class-available-updates-logger.php` | `AvailableUpdatesLogger` | `Available_Updates_Logger` | Core | WordPress core, plugin, and theme updates becoming available |
| 2 | `class-categories-logger.php` | `SimpleCategoriesLogger` | `Categories_Logger` | Core | Taxonomy term create/edit/delete (all taxonomies except nav_menu and site editor taxonomies) |
| 3 | `class-comments-logger.php` | `SimpleCommentsLogger` | `Comments_Logger` | Core | Comment post, status change (approve/hold/spam/trash), edit, delete |
| 4 | `class-connectors-logger.php` | `ConnectorsLogger` | `Connectors_Logger` | Core | Log forwarding connector API key add/remove |
| 5 | `class-core-files-logger.php` | `CoreFilesLogger` | `Core_Files_Logger` | Core | WordPress core file integrity violations (modified/restored) |
| 6 | `class-core-updates-logger.php` | `SimpleCoreUpdatesLogger` | `Core_Updates_Logger` | Core | WordPress core manual and auto-updates |
| 7 | `class-custom-entry-logger.php` | `CustomEntryLogger` | `Custom_Entry_Logger` | Core | Custom log entries via REST API |
| 8 | `class-export-logger.php` | `SimpleExportLogger` | `Export_Logger` | Core | WordPress export (Tools > Export) |
| 9 | `class-file-edits-logger.php` | `FileEditsLogger` | `File_Edits_Logger` | Core | Theme/plugin file edits via admin editor |
| 10 | `class-mail-failure-logger.php` | `MailFailureLogger` | `Mail_Failure_Logger` | Core | Failed email sends (wp_mail failures) |
| 11 | `class-media-logger.php` | `SimpleMediaLogger` | `Media_Logger` | Core | Media upload, update, delete, image editor edits, alt text changes |
| 12 | `class-menu-logger.php` | `SimpleMenuLogger` | `Menu_Logger` | Core | Navigation menu create/update/delete/location changes |
| 13 | `class-notes-logger.php` | `NotesLogger` | `Notes_Logger` | Core | Notes (internal comments on log events) add/edit/delete/resolve/reopen |
| 14 | `class-options-logger.php` | `SimpleOptionsLogger` | `Options_Logger` | Core | WordPress options updated/deleted, admin email change requests |
| 15 | `class-plugin-acf-logger.php` | `Plugin_ACF` | `Plugin_ACF_Logger` | Third-party (ACF) | Advanced Custom Fields field group save/update |
| 16 | `class-plugin-beaver-builder-logger.php` | `Plugin_BeaverBuilder` | `Plugin_Beaver_Builder_Logger` | Third-party (Beaver Builder) | Beaver Builder layout save, draft save, template save, admin save |
| 17 | `class-plugin-duplicate-post-logger.php` | `Plugin_DuplicatePost` | `Plugin_Duplicate_Post_Logger` | Third-party (Duplicate Post) | Post duplication via Yoast Duplicate Post |
| 18 | `class-plugin-enable-media-replace-logger.php` | `PluginEnableMediaReplaceLogger` | `Plugin_Enable_Media_Replace_Logger` | Third-party (Enable Media Replace) | Media file replacement |
| 19 | `class-plugin-jetpack-logger.php` | `SH_Jetpack_Logger` | `Plugin_Jetpack_Logger` | Third-party (Jetpack) | Jetpack module activate/deactivate |
| 20 | `class-plugin-limit-login-attempts-logger.php` | `Plugin_LimitLoginAttempts` | `Plugin_Limit_Login_Attempts_Logger` | Third-party (Limit Login Attempts) | Lockout clear, IP log clear, lockout count reset |
| 21 | `class-plugin-logger.php` | `SimplePluginLogger` | `Plugin_Logger` | Core | Plugin install, activate, deactivate, update, delete, auto-update toggle |
| 22 | `class-plugin-redirection-logger.php` | `Plugin_Redirection` | `Plugin_Redirection_Logger` | Third-party (Redirection) | Redirection plugin options save, redirect add |
| 23 | `class-plugin-two-factor-logger.php` | `PluginTwoFactorLogger` | `Plugin_Two_Factor_Logger` | Third-party (Two Factor) | Two-factor authentication login events |
| 24 | `class-plugin-user-switching-logger.php` | `PluginUserSwitchingLogger` | `Plugin_User_Switching_Logger` | Third-party (User Switching) | User switch/switch-back/switch-off |
| 25 | `class-plugin-wordfence-logger.php` | `PluginWordfenceLogger` | `Plugin_Wordfence_Logger` | Third-party (Wordfence) | Wordfence passkey login, authentication |
| 26 | `class-plugin-wp-ai-logger.php` | `PluginWPAILogger` | `Plugin_WP_AI_Logger` | Third-party (WP AI) | WordPress AI feature enable/disable/model change |
| 27 | `class-plugin-wp-crontrol-logger.php` | `PluginWPCrontrolLogger` | `Plugin_WP_Crontrol_Logger` | Third-party (WP Crontrol) | Cron event add/run/delete/edit/pause/resume, schedule add/delete |
| 28 | `class-post-logger.php` | `SimplePostLogger` | `Post_Logger` | Core | Post/page/CPT create, update, delete, trash, restore; REST and XMLRPC variants |
| 29 | `class-privacy-logger.php` | `SH_Privacy_Logger` | `Privacy_Logger` | Core | GDPR personal data export/erase requests and completions, privacy policy page changes |
| 30 | `class-role-capability-logger.php` | `SimpleRoleCapabilityLogger` | `Role_Capability_Logger` | Core | User role add/remove/capability changes |
| 31 | `class-simple-history-logger.php` | (internal) | `Simple_History_Logger` | Core | Simple History own settings changes, log cleared, RSS secret regenerated, log forwarding settings, events purged |
| 32 | `class-site-editor-logger.php` | `SiteEditorLogger` | `Site_Editor_Logger` | Core | Block theme templates, template parts, global styles, navigation, fonts |
| 33 | `class-site-health-logger.php` | `SiteHealthLogger` | `Site_Health_Logger` | Core | Site Health check results (passed/recommended/critical) |
| 34 | `class-theme-logger.php` | `SimpleThemeLogger` | `Theme_Logger` | Core | Theme switch, install, update, delete, customizer save, widget changes, custom background |
| 35 | `class-translations-logger.php` | `SH_Translations_Logger` | `Translations_Logger` | Core | WordPress translation updates |
| 36 | `class-user-logger.php` | `SimpleUserLogger` | `User_Logger` | Core | Login, logout, failed login, user create/delete, profile update, role change, password reset, application passwords, sessions |
| 37 | `class-simple-logger.php` | `SimpleLogger` | `Simple_Logger` | Core | Base logger for direct `SimpleLogger()->info(...)` calls |

Base classes (not instantiated as loggers themselves):
- `class-logger.php` - Abstract base `Logger` class

---

## 11. Services Inventory

All 48 service classes live in `inc/services/`. Each extends `Service` (`inc/services/class-service.php`).

| Class | File | What it does | Admin pages created |
|---|---|---|---|
| `Abilities_Service` | `class-abilities-service.php` | Registers WordPress Abilities API categories and abilities for Simple History. Adds capability controls to the general settings section. | None |
| `Action_Scheduler_Tracker` | `class-action-scheduler-tracker.php` | Sets the log initiator to `wp_cli` or `wp` during Action Scheduler queue processing, so cron-triggered events are attributed correctly. | None |
| `AddOns_Licences` | `class-addons-licences.php` | Manages premium add-on licence validation via Lemon Squeezy API. Initializes `Plugin_Updater` for each registered licensed plugin. | None |
| `Admin_Page_Premium_Promo` | `class-admin-page-premium-promo.php` | Adds the "Get Premium" promo/upsell page to the Simple History submenu. | Get Premium (`simple_history_promo_upsell`) |
| `Admin_Pages` | `class-admin-pages.php` | Adds the main "Simple History" top-level admin menu and the "Event Log" submenu page. Handles redirect from old dashboard location. | Event Log (`simple_history_view_events_page`) |
| `AI_Initiator_Detector` | `class-ai-initiator-detector.php` | Detects when events are triggered by an AI model (via OpenAI, etc.) and attaches AI context to the log entry. | None |
| `Alerts_Settings_Page_Teaser` | `class-alerts-settings-page-teaser.php` | Adds "Alerts" settings sub-tab as a teaser for the premium feature. | Settings sub-tab: Alerts |
| `Auto_Backfill_Service` | `class-auto-backfill-service.php` | On fresh install, backfills the log with existing posts, pages, and users so the log is not empty. Runs once on `admin_init`. | None |
| `Channels_Service` | `class-channels-service.php` | Manages log-forwarding channels (file, syslog, webhook, etc.). Loads and initializes enabled channels. | None |
| `Channels_Settings_Page` | `class-channels-settings-page.php` | Settings sub-tab for Log Forwarding: shows channel configuration UI. | Settings sub-tab: Log Forwarding |
| `CLI_Origin_Detector` | `class-cli-origin-detector.php` | Attaches `_initiator: wp_cli` context when events are logged from WP-CLI. | None |
| `Command_Palette` | `class-command-palette.php` | Registers a WordPress block editor command palette item "View event history" via `enqueue_block_editor_assets`. | None |
| `Dashboard_Widget` | `class-dashboard-widget.php` | Adds the Simple History dashboard widget via `wp_dashboard_setup`. | Dashboard widget |
| `Dropins_Loader` | `class-dropins-loader.php` | Instantiates all dropin classes (from `dropins/` directory) on `after_setup_theme`. | None (dropins add their own) |
| `Email_Report_Service` | `class-email-report-service.php` | Weekly email digest: schedules cron, sends digest email with activity stats. Settings sub-tab and one-click opt-in flow. | Settings sub-tab: Email Reports |
| `Experimental_Features_Page` | `class-experimental-features-page.php` | Admin page for enabling/disabling experimental features (only shown in dev mode). | Experimental features page |
| `Failed_Login_Limit_Service` | `class-failed-login-limit-service.php` | Suppresses excessive failed-login log events after a threshold, replacing them with a summary event. Uses options `sh_core_failed_login_count` and `sh_core_failed_login_total_suppressed`. | None |
| `Failed_Logins_Settings_Page_Teaser` | `class-failed-logins-settings-page-teaser.php` | Settings sub-tab teaser for premium failed-login-attempts analytics. | Settings sub-tab: Failed login attempts |
| `First_Purge_Notice_Service` | `class-first-purge-notice-service.php` | Shows an admin notice before the first database purge on new installs, warning that old events will be deleted. | None |
| `History_Insights_Sidebar_Service` | `class-history-insights-sidebar-service.php` | Outputs quick-stat cards in the event log sidebar. Enqueues sidebar JS/CSS. | None |
| `Import_Handler` | `class-import-handler.php` | Handles import of log data (JSON/CSV) via admin-post actions. | None |
| `Licences_Settings_Page` | `class-licences-settings-page.php` | Settings sub-tab for managing premium add-on licence keys. | Settings sub-tab: Licences |
| `License_Reminder_Service` | `class-license-reminder-service.php` | Shows a dismissible licence-renewal reminder card in the event log sidebar. | None |
| `Loggers_Loader` | `class-loggers-loader.php` | Instantiates all logger classes (from `loggers/` directory plus external loggers) on `after_setup_theme`. | None |
| `Mail_Failure_Tracker` | `class-mail-failure-tracker.php` | Tracks email send failures across requests. Paired with `Mail_Failure_Logger`. | None |
| `Menu_Service` | `class-menu-service.php` | Owns the `Menu_Manager` instance. Calls `register_pages()` at `admin_menu` priority 100. Handles redirect when a menu page should redirect to its first child. | None (orchestrator) |
| `Message_Control_Settings_Page_Teaser` | `class-message-control-settings-page-teaser.php` | Settings sub-tab teaser for premium per-logger message control. | Settings sub-tab: Message Control |
| `Network_Menu_Items` | `class-network-menu-items.php` | Adds "View History" links to the WordPress admin bar: one under "site-name" and one per site in the network admin bar. | None |
| `Notification_Bar` | `class-notification-bar.php` | Displays admin-page-level notification bars (e.g. first-run notices). | None |
| `Plugin_List_Info` | `class-plugin-list-info.php` | Adds "View changelog" and support links to the Simple History row on the plugins list page (`plugin_row_meta`). | None |
| `Plugin_List_Link` | `class-plugin-list-link.php` | Adds "View event log" action link to the Simple History row on the plugins list page (`plugin_action_links`). | None |
| `Post_History_Column` | `class-post-history-column.php` | Adds a "History" column to post list tables for all public post types. | None |
| `Post_Row_Actions` | `class-post-row-actions.php` | Adds "View history" quick-action link to each row in post/page list tables. | None |
| `Privacy_Data_Handler` | `class-privacy-data-handler.php` | Registers Simple History with WordPress personal data tools (exporter and eraser via `wp_privacy_personal_data_exporters` / `erasers`). Adds privacy policy content. | None |
| `Privacy_Settings_Page` | `class-privacy-settings-page.php` | Settings sub-tab for Privacy & Data: shows GDPR export/erase explanation. | Settings sub-tab: Privacy & Data |
| `REST_API` | `class-rest-api.php` | Registers all REST API routes (delegates to controller classes). Registers user meta for events-view preference and sidebar visibility. | None |
| `Review_Reminder_Service` | `class-review-reminder-service.php` | Shows a dismissible admin notice asking users to review the plugin on WordPress.org. | None |
| `Scripts_And_Templates` | `class-scripts-and-templates.php` | Enqueues the main CSS and JS on Simple History admin pages. Calls `admin_css()` and `admin_js()` on all loggers. Adds premium body class. | None |
| `Setup_Database` | `class-setup-database.php` | Creates and migrates the two database tables through 10 migration steps. | None |
| `Setup_Log_Filters` | `class-setup-log-filters.php` | Registers action hooks for all PSR-3 log levels (`simple_history_log`, `simple_history_log_info`, etc.) so external code can log events. | None |
| `Setup_Pause_Resume_Actions` | `class-setup-pause-resume-actions.php` | Registers `simple_history/pause_logging` and `simple_history/resume_logging` actions that add/remove the `simple_history/log/do_log` false filter. | None |
| `Setup_Purge_DB_Cron` | `class-setup-purge-db-cron.php` | Schedules the daily `simple_history/maybe_purge_db` cron. On Sundays it purges events older than retention days in batches of 100,000 rows. | None |
| `Setup_Settings_Page` | `class-setup-settings-page.php` | Adds the Settings admin page and the General settings tab/sub-tab. Registers all general settings fields. | Settings (`simple_history_settings_page`) |
| `Simple_History_Updates` | `class-simple-history-updates.php` | Provides changelog/what's-new details for specific Simple History plugin update versions (via `simple_history/pluginlogger/plugin_updated_details/simple-history/{version}` filters). | None |
| `Start_Page_Service` | `class-start-page-service.php` | Adds a "Start page after login" option to user profiles. Can redirect to Simple History after login. | None |
| `Stats_Service` | `class-stats-service.php` | Adds the History Insights admin page. Enqueues stats JS/CSS. Renders the stats page content. | History Insights (`simple_history_stats_page`) |
| `Status_Box_Service` | `class-status-box-service.php` | Outputs the status indicator box in the page header title area. | None |
| `Stealth_Mode` | `class-stealth-mode.php` | When a `SIMPLE_HISTORY_STEALTH_MODE` constant or filter enables it, hides Simple History from the admin menu, admin bar, dashboard, and REST API index. | None |
| `Tips_Service` | `class-tips-service.php` | Outputs rotating usage tips in the event log page sidebar. | None |
| `Welcome_Message_Service` | `class-welcome-message-service.php` | Shows a welcome admin notice on first install. | None |
| `Whats_New_Service` | `class-whats-new-service.php` | Shows "What's new in Simple History" banners/cards after plugin updates. | None |
| `WP_CLI_Commands` | `class-wp-cli-commands.php` | Registers WP-CLI commands for Simple History (clear log, list events, etc.). | None |

---

## 12. Assets Inventory

### SVG icons (`css/icons/`)

62 Material Symbols SVG files used as CSS backgrounds for `.sh-Icon--*` classes. Key files:

`account_circle`, `add_box`, `archive`, `auto_delete`, `autorenew`, `bar_chart`, `bolt`, `build`, `check`, `check_circle`, `dashboard`, `download`, `edit`, `experiment`, `extension`, `filter_list`, `format_list_numbered`, `grid_view`, `group_add`, `help`, `history`, `history_toggle_off`, `info`, `keep`, `keep_off`, `key`, `kid_star`, `license`, `link`, `lock`, `lock_clock`, `map`, `mark_email_unread`, `merge_type`, `moving`, `mystery`, `no_accounts`, `open_in_new`, `overview`, `pages`, `person_alert`, `preview`, `refresh`, `rss_feed`, `schedule_send`, `settings`, `sync_arrow_down`, `thumb_up`, `toggle_on`, `troubleshoot`, `tune`, `verified`, `verified_user`, `visibility`, `visibility_lock`, `volunteer_activism`, `vpn_lock`, `web`, `workspace_premium`

Email category PNG icons (`css/icons/email/`):
`comments.png`, `media.png`, `notes.png`, `plugins.png`, `posts.png`, `themes.png`, `users.png`, `wordpress.png`

### Images (`assets/images/`)

| File | Purpose |
|---|---|
| `black-week.svg` | Black Friday promotion graphic |
| `email-reports-badge.svg` | Email reports feature badge |
| `map-img-blur.jpg` | Blurred map background for IP info dropin |
| `oderland-logo.svg` | Oderland hosting partner logo |
| `user-card-premium-details.png` | Screenshot for premium user card details |
| `user-card-with-premium-context.png` | Screenshot: user card with premium context |
| `user-card-with-premium.png` | Screenshot: user card with premium |
| `user-card-without-premium-context.png` | Screenshot: user card without premium context |
| `user-card-without-premium.png` | Screenshot: user card without premium |
| `woocommerce-logger-product-edit.png` | Screenshot for WooCommerce logger |

### Logo/brand assets (`css/`)

| File | Purpose |
|---|---|
| `css/simple-history-logo.png` | Full Simple History logotype, used in the admin page header (1000x156px) |
| `css/simple-history-logo-icon.svg` | Clock icon SVG (standalone) |

---

## 13. Cron Events

All cron events are registered with `wp_schedule_event()` and cleaned up with `wp_unschedule_hook()` on uninstall.

| Hook name | Recurrence | Purpose | Registered by |
|---|---|---|---|
| `simple_history/maybe_purge_db` | `daily` | Checks if it is Sunday, then purges events older than retention days from the database in batches. | `Setup_Purge_DB_Cron` |
| `simple_history/email_report` | `weekly` (next Monday) | Sends the weekly email activity digest to configured recipients. | `Email_Report_Service` |
| `simple_history/core_files_integrity_check` | `daily` | Checks WordPress core file integrity and logs any modifications or restorations. | `Core_Files_Logger` |
| `simple_history_cleanup_log_files` | (single, on demand) | Cleans up old log files for the file-channel log-forwarding feature. | `File_Channel` (channels system) |
| `simple_history/mail_failure_logger/write_summary` | single event (scheduled when failures occur) | Writes the batched mail-failure summary to the log after the failure window expires. | `Mail_Failure_Logger` |

---

## 14. Admin Bar

Registered by `Network_Menu_Items` (`inc/services/class-network-menu-items.php`) via `admin_bar_menu` at priority 40.

### Single-site node

| Field | Value |
|---|---|
| Node ID | `simple-history-view-history` |
| Parent | `site-name` (the site name node added by WordPress core) |
| Title | `View History` |
| href | Result of `Helpers::get_history_admin_url()` |
| CSS class | `ab-item--simplehistory` |
| Capability required | `Helpers::current_user_can_view_history()` |
| Shown when | User is logged in and `simple_history/add_admin_bar_menu_item` filter returns true |

### Multisite network nodes

For each blog the current user has access to (and where Simple History is active):

| Field | Value |
|---|---|
| Node ID | `simple-history-blog-{blog_id}` |
| Parent | `blog-{blog_id}` (the per-site node added by WordPress core) |
| Title | `View History` |
| href | History admin URL for that blog |
| CSS class | `ab-item--simplehistory` |
| Shown when | Is multisite, user is logged in, user has view-history capability on that blog, Simple History is network-active on that blog |

### Admin bar quick-view panel

The `RSS_Dropin` or `React_Dropin` (admin bar variant) registers an additional top-level or secondary admin bar node that opens a quick-view flyout panel showing the most recent events. This is powered by `build/index-admin-bar.js` and styled by `build/index-admin-bar.css`. The node is added by the admin bar dropin (`dropins/class-react-dropin.php` handles the admin bar panel content via `simple_history/history_page/gui_wrap_top`).

---

## 15. Dashboard Widget

Registered by `Dashboard_Widget` (`inc/services/class-dashboard-widget.php`) via `wp_dashboard_setup`.

| Field | Value |
|---|---|
| Widget ID | `simple_history_dashboard_widget` |
| Title | `Simple History` |
| Callback | `Dashboard_Widget::dashboard_widget_output()` |
| Capability required | `Helpers::setting_show_on_dashboard()` must be true AND `Helpers::current_user_can_view_history()` must be true |
| Filter | `simple_history/show_dashboard_widget` (boolean, default true) |

The callback fires the action `simple_history/dashboard/before_gui`. The `React_Dropin` hooks into this action at priority 1 and outputs the `<div id="simple-history-dashboard-widget">` mount point for the React app. The React app (`build/index.js`) then renders a compact event log view in the dashboard widget, fetching events from the REST API with a reduced `per_page` setting (`simple_history_pager_size_dashboard`, default 5).
