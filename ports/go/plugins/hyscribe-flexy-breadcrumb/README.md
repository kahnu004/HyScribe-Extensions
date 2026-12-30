# HyScribe Flexy Breadcrumb

Drop-in port for Flexy Breadcrumb 1.3.2 by PressTigers, GPL-3.0-or-later.

HyScribe Flexy Breadcrumb is a HyScribe plugin, written in Go and built with
TinyGo, that ports the WordPress plugin Flexy Breadcrumb: a breadcrumb
navigation system with Schema.org structured data, customizable separator,
home icon, word and character limits, typography settings, and RTL support.
HyScaler is the author of this port.

## Credit

- Original: Flexy Breadcrumb 1.3.2, https://wordpress.org/plugins/flexy-breadcrumb/
- Pinned archive: https://downloads.wordpress.org/plugin/flexy-breadcrumb.1.3.2.zip (SHA-256 be8c4f442bcbc92369ef18377f7f4ba8266188d4cdf4cc3abcf97872938aabcf)
- Original author: PressTigers
- Original licence: GPL-3.0-or-later
- This port is AGPL-3.0-or-later.

## Independence

HyScribe Flexy Breadcrumb is an independent port. It is not made, endorsed,
sponsored or supported by PressTigers.

## What is ported

- The `[flexy_breadcrumb]` shortcode with all breadcrumb context types:
  - Front/home page (with show_on_front setting)
  - Pages (with hierarchical parent chain)
  - Single posts (with category, date, or tag hierarchy)
  - Custom post types (with archive link and taxonomy hierarchy)
  - Category archives (with parent category chain)
  - Tag archives
  - Custom taxonomy archives (with ancestor chain)
  - Post type archives
  - Day, month, and year date archives
  - Author archives
  - Search results
  - 404 error page
  - Blog index page
  - Pagination (Page N breadcrumb)
- Schema.org microdata on every breadcrumb item
- JSON-LD BreadcrumbList structured data
- Customizable separator character
- Font Awesome home icon with icon picker support
- Word and character limit on breadcrumb titles
- Ending character (ellipsis) for truncated titles
- Post hierarchy options: category, date, or tags
- Typography settings: text color, link color, separator color, background color, font size
- Dynamic inline CSS via wp_add_inline_style
- RTL support with dir attribute and fbc-rtl class
- Shortcode attributes: show_on_front, dir, rtl
- Settings page with General and Typography tabs
- Activation defaults
- Fuzz targets: `FuzzEscHTML`, `FuzzStripTags`, `FuzzLimitString`,
  `FuzzEscURL`, `FuzzRenderJSONLD`, `FuzzIconClass`
- Frontend CSS and JS assets
- Font Awesome CSS for icons
- Accessible markup with aria-label, aria-current, aria-hidden

## Not yet ported

- WooCommerce shop page breadcrumb (requires WooCommerce integration)
- Simple Job Board integration (requires plugin-specific taxonomy)
- Admin page font awesome icon picker JS (admin-only interactivity)
- Admin page color picker JS (admin-only interactivity)
- Admin footer PressTigers branding
- Filter hooks: fbc_template_params, fbc_display_on_front_page, flexy_breadcrumb_is_rtl, flexy_breadcrumb_output, sep_fb_event_listing_shortcode, flexy_breadcrumb_enqueue_font_awesome, flexy_breadcrumb_enqueue_scripts, flexy_breadcrumb_custom_css, fbc_sanitize_settings (SDK does not expose apply_filters for custom hooks)
- Internationalization / text domain translations
- The flexy_breadcrumb() PHP template tag (shortcode replacement covers this)

## Building and testing

See [../../AGENTS.md](../../AGENTS.md). `go test -cover ./fb/` and
`HYSCRIBE_SRC=<checkout> ./build.sh [out folder]`.

## Release notes

See [CHANGELOG.md](CHANGELOG.md).
