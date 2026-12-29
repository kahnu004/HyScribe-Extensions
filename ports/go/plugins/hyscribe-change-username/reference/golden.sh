#!/bin/sh
# SPDX-License-Identifier: AGPL-3.0-or-later
#
# Records the Change Username plugin's PHP behaviour into
# tests/golden/golden.tsv. Requires WP_PATH to point at a WordPress
# installation with the change-username plugin extracted in wp-content/plugins/.
#
# Usage: WP_PATH=/path/to/wordpress ./reference/golden.sh
set -eu
: "${WP_PATH:?set WP_PATH to a WordPress installation}"

here=$(cd "$(dirname "$0")" && pwd)
root=$(cd "$here/.." && pwd)
out="$root/tests/golden"
mkdir -p "$out"

# Dump the database before recording so we can restore it after.
db_dump=$(mktemp)
trap 'wp --path="$WP_PATH" db import "$db_dump" --quiet 2>/dev/null; rm -f "$db_dump"' EXIT
wp --path="$WP_PATH" db export "$db_dump" --set-gtid-purged=OFF --quiet 2>/dev/null

# Install the plugin if needed.
plugin_dir="$WP_PATH/wp-content/plugins/change-username"
if [ ! -d "$plugin_dir" ]; then
  echo "Plugin not found at $plugin_dir" >&2
  echo "Extract change-username.1.0.3.zip into $WP_PATH/wp-content/plugins/" >&2
  exit 1
fi

php "$here/golden.php" "$WP_PATH" > "$out/golden.tsv"
echo "Recorded $(wc -l < "$out/golden.tsv" | tr -d ' ') rows to $out/golden.tsv"
