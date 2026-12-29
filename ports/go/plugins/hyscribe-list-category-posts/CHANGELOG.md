<!-- SPDX-License-Identifier: AGPL-3.0-or-later -->

# Changelog

## 0.96.0

Initial port of List Category Posts 0.96.0 by Fernando Briano.

Ported:
- `[catlist]` shortcode with 100+ parameters
- Settings page (Number of Posts, Pagination, Order by, Order)
- Activation defaults (numberposts option)
- Plugin row meta links
- Pagination rendering
- Post title, date, modified date, author, excerpt, content display
- Category link header and category description
- Post tags and categories display
- Custom fields display
- Thumbnail display
- Conditional title
- Comments count
- Title limit with ellipsis
- Multiple output templates (ul, ol, div)
- Morelink and posts morelink
- CSS class customization for all elements
- Tag/class wrapping for every output element
- Query building: category AND/OR relationships, exclude/include posts,
  post type, post status, post parent, search, tags, year/month,
  author, date query (before/after), meta query (custom field filtering),
  taxonomy query, orderby/order, offset
- XSS prevention: script tag rejection in wrapper
- Widget (ListCategoryPostsWidget) with front-end render callback (SDK 0.9)

Not yet ported:
- Template system (PHP file inclusion cannot be replicated in WASM)
- i18n / translations (SDK 0.8 does not support load_plugin_textdomain)
- Pagination CSS enqueue from theme directories
- `starting_with` filter (requires direct SQL manipulation)
- `categorypage` parameter (requires current category detection from URL)
- `currenttags` and `currentterms` parameters (requires current post tag lookup)
- `main_query` parameter (query_posts replacement)
- `cat_sticky_posts` parameter (requires sticky_posts option + sub-query)
- `main_cat_only` parameter (requires Yoast SEO primary category detection)
- YouTube thumbnail fallback
- Password-protected post handling
