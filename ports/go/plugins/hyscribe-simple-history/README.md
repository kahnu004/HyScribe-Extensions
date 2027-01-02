<!-- SPDX-License-Identifier: AGPL-3.0-or-later -->

# HyScribe Simple History

Drop-in port of [Simple History](https://wordpress.org/plugins/simple-history/)
5.39.1 to Go for HyScribe.

Simple History is an audit log for WordPress. It tracks changes to posts,
users, plugins, settings, comments, taxonomy terms, and media, and presents
them in a log page, dashboard widget, and REST API.

## What is ported

- **Database**: two own tables (`simple_history`, `simple_history_contexts`)
  created on activation, dropped on uninstall
- **Post logger**: `transition_post_status` and `delete_post` hooks log post
  creation, updates, trashing, restoring, and deletion
- **User logger**: `wp_login`, `wp_logout`, and `wp_login_failed` hooks log
  logins, logouts, and failed login attempts
- **Plugin logger**: `activated_plugin` and `deactivated_plugin` hooks log
  plugin activation and deactivation
- **Options logger**: `updated_option` hook logs settings changes (skips
  the plugin's own options and transient options)
- **Comment logger**: `transition_comment_status` and `delete_comment` hooks
  log comment status changes and deletions
- **Term logger**: `created_term`, `delete_term`, and `edited_term` hooks
  log taxonomy term changes
- **Media logger**: `add_attachment` and `delete_attachment` hooks log media
  uploads and deletions
- **Theme logger**: `switch_theme` hook logs theme switches
- **Self logger**: logs when the log is cleared
- **Admin page**: top-level "Simple History" menu with server-rendered event
  log table, pagination, and "Clear log" button
- **Settings page**: submenu under Simple History with checkboxes for
  dashboard, page, admin bar visibility, items per page, retention days,
  and RSS feed toggle
- **Dashboard widget**: shows the latest events (configurable count)
- **REST API**: `simple-history/v1/events` endpoint (GET) with pagination
  and search parameters
- **Plugin action links**: "View history" link on the Plugins screen
- **Database purge cron**: daily scheduled event that removes events older
  than the configured retention period
- **IP masking**: the last octet of IPv4 addresses is masked before storage

## Not yet ported

- Admin bar quick view (the node is registered but the dropdown UI requires
  JavaScript that is not shipped)
- RSS feed
- Weekly email reports
- WP-CLI commands
- Theme logger: install, update, delete, and customizer changes (theme
  switching IS ported via the `switch_theme` hook)
- Core updates logger
- File edits logger
- Menu logger
- Privacy logger
- Translations logger
- Site health and site editor loggers
- Third-party plugin loggers (ACF, Jetpack, WooCommerce, etc.)
- React-based log UI (the port uses a server-rendered HTML table)
- Event aggregation (occasions grouping by occasionsID)
- Export (CSV/JSON)
- Backfill of existing data on activation
- Detective mode
- Event reactions and sticky events
- Sidebar stats and add-on panels

## Host limitations

- `get_comment_field` may not be served; the comment logger cannot always
  read comment_post_ID to look up the post title
- `get_term_field` may not be served; term names are best-effort
- The host does not serve `wp_login_failed` with the user object in some
  configurations, so failed logins are always logged as "unknown user"

## Building

```sh
HYSCRIBE_SRC=../../../../HyScribe ./build.sh
```

Needs Go 1.26, TinyGo 0.45, wasm-tools 1.264, git, curl, unzip, zip, and
sha256sum.

## Testing

```sh
go test -cover ./sh/
```

### Fuzz targets

- `FuzzEscHTML`: entity-aware HTML escaping without double-escaping
- `FuzzJSONString`: JSON string literals with control char escaping
- `FuzzFormatMessage`: message template formatting with XSS in values

## Licence

The port is AGPL-3.0-or-later. The original Simple History is GPL-2.0-or-later
(readme.txt says "GPLv2 or later").
