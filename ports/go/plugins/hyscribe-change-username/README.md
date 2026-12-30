# HyScribe Change Username

Drop-in port for Change Username 1.0.3 by Danny van Kooten (ibericode),
GPL-3.0-or-later.

HyScribe Change Username is a HyScribe plugin, written in Go and built with
TinyGo, that ports the WordPress plugin Change Username: it lets
administrators change any WordPress username from the user edit screen.
HyScaler is the author of this port.

## Credit

- Original: Change Username 1.0.3, https://wordpress.org/plugins/change-username/
- Pinned archive: https://downloads.wordpress.org/plugin/change-username.1.0.3.zip
  (SHA-256 `950f9c55491f366a65adee2abf8f8d500e846c6aa20c62e8eeb3b48ab4275793`)
- Original author: Danny van Kooten (ibericode)
- Original licence: GPL-3.0-or-later
- This port is AGPL-3.0-or-later (GPL-3.0-or-later is compatible with AGPL-3.0-or-later).

## Independence

HyScribe Change Username is an independent port. It is not made, endorsed,
sponsored or supported by Danny van Kooten or ibericode.

## What is ported

- **Username change via Ajax**: administrators with `edit_users` see a
  "Change" link on the user edit screen (profile.php and user-edit.php).
  Clicking it reveals an inline form; submitting it changes the user's
  sign in name through the host's `update-login`, which validates length
  (3 to 60 characters), sanitizes via `sanitize_user`, checks
  `illegal_user_logins`, ensures uniqueness, updates the display name and
  nicename where they matched the old login, fires `profile_update` and
  ends every session of the user.
- **Client side script**: the original's `assets/js/script.min.js` is
  shipped unchanged.
- **Nonce protection**: every Ajax request carries and verifies a nonce.
- **Fuzz targets**: `FuzzPostField`, `FuzzEscHTML`, `FuzzResponseJSON`,
  `FuzzJSONIntField`, `FuzzQueryParam`, `FuzzParseUint`.

The host's `update-login` replaces the original's three raw SQL queries and
all its validation logic with a single call that does the same work and
additionally ends the user's sessions (the PHP plugin does not).

## Not yet ported

- **Multisite super admin retention**: the PHP plugin updates the
  `site_admins` option when renaming a super admin. The host's
  `update-login` already handles the rename itself; the super admin list
  is a Multisite feature not yet exposed by the SDK. Single site installs
  are unaffected.

## Building and testing

See [../../AGENTS.md](../../AGENTS.md). `go test -cover ./cu/` and
`HYSCRIBE_SRC=<checkout> ./build.sh [out folder]`.

## Release notes

See [CHANGELOG.md](CHANGELOG.md).
