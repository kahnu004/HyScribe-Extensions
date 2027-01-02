<!-- SPDX-License-Identifier: AGPL-3.0-or-later -->

# HyScribe Export All URLs

Drop-in port of [Export All URLs](https://wordpress.org/plugins/export-all-urls/)
6.0 by Atlas Gondal to Go for HyScribe.

Export All URLs is a data extraction tool for WordPress. It lets administrators
export post titles, URLs, categories, tags, authors, dates, word counts, excerpts,
and more from any post type, filtered by status, author, and date range. Results
can be displayed in the dashboard or downloaded as CSV or JSON.

## What is ported

- **Admin page**: Tools > Export All URLs with Export and Snapshots tabs
- **Export tab**: post type selector, field picker with collapsible groups and
  presets (SEO basics, Full audit, None), status filter, date range filter,
  author filter, exclude domain option, post range option, custom filename,
  CSV and JSON download format selection, Display Here inline table
- **Snapshots tab**: take snapshot, list saved snapshots with date/label/count,
  compare two snapshots or latest vs live, diff summary cards (Added, Removed,
  Modified, Notable), diff table with badge pills and suspicious row highlighting,
  download diff as CSV or JSON
- **Database**: two own tables (`eau_snapshots`, `eau_snapshot_items`) created on
  activation, dropped on uninstall
- **Plugin action links**: "Export URLs" link on the Plugins screen
- **Original CSS and JS**: shipped unchanged in the package
- **CSV formula injection protection**: cells starting with = + - @ are neutralized

## Not yet ported

- Streamed CSV/JSON file downloads (the host does not serve `admin-post.php`
  or file streaming; CSV/JSON output will be added when the SDK supports it)
- Multilingual support (WPML/Polylang language and translation URL columns)
- Post data extraction via WP_Query (the export tab renders the form but actual
  post querying requires host calls not yet available)
- Snapshot fingerprinting (content hashing, taxonomy hashing, meta hashing)
- User meta for last-used field selection persistence
- Activation redirect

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

- `FuzzEscHTML`: entity-aware HTML escaping
- `FuzzNeutralize`: CSV formula injection protection
- `FuzzJSONString`: JSON string literals with control char escaping

## Licence

The port is AGPL-3.0-or-later. The original Export All URLs is GPL-2.0-or-later
(readme.txt says "GPLv2 or later").
