<!-- SPDX-License-Identifier: AGPL-3.0-or-later -->

# Changelog

## 1.0.3

Initial port of Change Username 1.0.3, written in Go as a TinyGo plugin
component (SDK 0.9).

- Ajax handler that changes any WordPress username from the user edit screen
- Uses the host's `update-login` for validation, sanitization and the rename
- Ships the original's minified script (`assets/js/script.min.js`)
- Fuzz targets for the JSON field parser, the HTML escaper and the response builder
