# HyScribe List Category Posts

Drop-in port for List Category Posts 0.96.0 by Fernando Briano, GPL-2.0-or-later.

HyScribe List Category Posts is a HyScribe plugin, written in Go and built with
TinyGo, that ports the WordPress plugin List Category Posts: a shortcode plugin
that lists posts by category, tag, author and more using the `[catlist]`
shortcode with over 100 parameters for customization. HyScaler is the author
of this port.

## Credit

- Original: List Category Posts 0.96.0, https://wordpress.org/plugins/list-category-posts/
- Pinned archive: https://downloads.wordpress.org/plugin/list-category-posts.0.96.0.zip
  (SHA-256 3a3b96e91590b45073f5c16f37f686fb08e304d32b87780e8141c8e4491a3d69)
- Original author: Fernando Briano
- Original licence: GPL-2.0-or-later (readme.txt: "GPLv2 or later"; main file header:
  "version 3 of the License, or any later version")
- This port is AGPL-3.0-or-later.

## Independence

HyScribe List Category Posts is an independent port. It is not made, endorsed,
sponsored or supported by Fernando Briano.

## What is ported

### Wired today

- **[catlist] shortcode**: Registration and execution via SDK 0.9's shortcode
  and query interfaces. All 100+ shortcode parameters are parsed. The query
  builder translates parameters into WP_Query JSON arguments. Post data
  (title, permalink, date, author, excerpt, content, thumbnail, tags,
  categories, custom fields, comments count) is fetched from the host.

- **Settings page**: Under Settings > List Category Posts, with four options
  (Number of Posts, Pagination, Order by, Order). Uses the load- action
  pattern with nonce verification, capability check, and wp_die on failure.

- **Activation**: Sets the default `numberposts` option to 10.

- **Fuzz targets**: `FuzzParseAtts`, `FuzzParseJSONObject`, `FuzzTrimExcerpt`,
  `FuzzBuildQueryArgs`, `FuzzEscHTML`, `FuzzStripShortcodes`, `FuzzStripAllTags`.

- **Plugin row meta**: Adds "How to use" link to the plugin's row on the
  Plugins page.

- **Rendering**: The default template is reimplemented in Go with support
  for ul, ol, and div outer tags. Every output element supports custom
  HTML tag wrapping and CSS class assignment. Conditional title, category
  link header, category description, morelink, and pagination are all
  rendered.

- **Widget** (ListCategoryPostsWidget): Registered via SDK 0.9's
  `register_widget()`. The widget renders the same list as the shortcode
  with the saved instance settings (category, limit, orderby, date,
  author, excerpt, thumbnail, pagination). The widget form (Appearance >
  Widgets) is served by WordPress/HyScribe's built-in Widgets screen;
  this port supplies only the front-end render callback.

### Not yet ported

The following features require capabilities the WASM environment does not
provide:

- **Template system**: PHP templates loaded from the theme's
  `list-category-posts/` directory cannot be replicated in WASM.
  The port uses the built-in default template.

- **i18n / translations**: `load_plugin_textdomain()` is not supported.
  All strings are in English.

- **Pagination CSS**: The original enqueues `lcp_paginator.css` from the
  plugin or theme directory. The port does not ship or enqueue this file.

- **`starting_with` parameter**: Requires a `posts_where` SQL filter
  (`WHERE post_title LIKE ...`) which is not available in the SDK.

- **`categorypage` parameter**: Requires detecting the current category
  from the URL query variable, which is not reliably available.

- **`currenttags` / `currentterms`**: Require the current post's terms,
  which are not available in a shortcode context.

- **`main_query` parameter**: Uses `query_posts()` which replaces the
  main query. The port always uses a standard WP_Query.

- **`cat_sticky_posts`**: Requires reading the `sticky_posts` option
  and running a sub-query to prepend sticky posts.

- **`main_cat_only`**: Requires Yoast SEO primary category detection
  or `posts_results` filter.

- **YouTube thumbnail fallback**: Requires parsing post content for
  YouTube URLs, which is fragile and rarely used.

- **Password-protected posts**: `post_password_required()` and
  `get_the_password_form()` are not available via the SDK.

- **`exclude_tags` parameter**: Requires `get_term_by()` for tag slug
  to ID resolution.

## Building and testing

See [../../AGENTS.md](../../AGENTS.md). `go test -cover ./lcp/` and
`HYSCRIBE_SRC=<checkout> ./build.sh [out folder]`.

## Release notes

See [CHANGELOG.md](CHANGELOG.md).
