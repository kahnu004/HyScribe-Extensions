# HyScribe Shortcoder

Drop-in port for Shortcoder 6.7 by Aakash Chakravarthy, GPL-2.0-or-later.

HyScribe Shortcoder is a HyScribe plugin, written in Go and built with TinyGo,
that ports the WordPress plugin Shortcoder: a plugin that lets users create
custom shortcodes for HTML, JavaScript and CSS snippets and use them in posts
and pages with the `[sc]` shortcode. HyScaler is the author of this port.

## Credit

- Original: Shortcoder 6.7, https://wordpress.org/plugins/shortcoder/
- Pinned archive: https://downloads.wordpress.org/plugin/shortcoder.6.7.zip
  (SHA-256 11769f1da6c302670596096be58f15ab0a77bac397d9d7c0817d7bdaf1801b04)
- Original author: Aakash Chakravarthy
- Original licence: GPL-2.0-or-later (readme.txt: "GPLv2 or later")
- This port is AGPL-3.0-or-later.

## Independence

HyScribe Shortcoder is an independent port. It is not made, endorsed, sponsored
or supported by Aakash Chakravarthy.

## What is ported

### Wired today

- **[sc] shortcode**: Looks up shortcoder posts by name or sc_id, checks display
  conditions (disabled, device filtering, admin hide), replaces custom parameters
  (`%%param:default%%`), WordPress parameters (`$$url$$`, `$$title$$`, `$$post_id$$`,
  `$$site_name$$`, date parameters, etc.), and custom fields
  (`$$custom_field:name:default$$`), then passes the result through the host's
  `do_shortcode` for nested shortcode execution.

- **Custom post type**: Registers `shortcoder` post type, keeping the
  original's data format so existing shortcoder posts work. The `sc_tag`
  taxonomy is not registered as the manifest does not support declaring
  custom taxonomies yet.

- **Settings page**: Under Shortcoder > Settings, with six options (default editor,
  default content, list content, sanitize custom parameters, sanitize custom fields,
  allow editor insert). Uses the load- action pattern with nonce verification,
  capability check, and wp_die on failure. Merges into stored option to preserve
  unknown keys.

- **Plugin action links**: Adds "View shortcodes" link to the Plugins page.

- **Activation**: Sets the `shortcoder_version` option.

- **Fuzz targets**: `FuzzReplaceCustomParams`, `FuzzReplaceCustomFields`,
  `FuzzParseSettings`, `FuzzParseJSONObject`, `FuzzEscHTML`.

### Not yet ported

- **Admin post editor UI**: The edit screen with code/text/visual editors, the
  meta boxes for per-shortcode settings, and the CodeMirror integration require
  full WordPress admin screen integration that the SDK does not provide.

- **TinyMCE button and Gutenberg block**: The editor integration for inserting
  shortcodes requires the classic and block editor APIs.

- **Insert window**: The admin-ajax popup for browsing and inserting shortcodes.

- **Import/export**: The guidance UI linking to WordPress native export/import.

- **Changelog popup**: Fetches release notes from GitHub on update.

- **Custom columns**: The "Shortcode" and "Description" columns in the All
  Shortcodes list require the `manage_posts_columns` integration.

- **i18n / translations**: `load_plugin_textdomain()` is not supported.

- **Migration**: The upgrade path from pre-5.0 option-based storage to custom
  post type storage is not ported.

- **Custom capabilities**: Role-based capabilities (`edit_shortcoder`,
  `edit_shortcoders`, etc.) are registered by the original on activation.
  The port does not register them.

- **Block execution**: `do_blocks()` for shortcode content with
  `_sc_execute_blocks=yes` is not available via the SDK.

## Building and testing

See [../../AGENTS.md](../../AGENTS.md). `go test -cover ./sc/` and
`HYSCRIBE_SRC=<checkout> ./build.sh [out folder]`.

## Release notes

See [CHANGELOG.md](CHANGELOG.md).
