#!/bin/sh
# SPDX-License-Identifier: AGPL-3.0-or-later
#
# Records Simple History 5.39.1 as PHP WordPress runs it: golden.php's
# output into tests/golden/golden.tsv.
#
# Needs a WordPress install with Simple History 5.39.1 installed.
#   WP_PATH=/path/to/wordpress ./golden.sh
# or:
#   ./golden.sh [/path/to/wordpress]
set -eu
here=$(cd "$(dirname "$0")" && pwd)
port=$(cd "$here/.." && pwd)
golden=$port/tests/golden
wp_path=${1:-${WP_PATH:?set WP_PATH or pass the WordPress path as an argument}}
plugin_dir=$wp_path/wp-content/plugins/simple-history

if [ ! -f "$plugin_dir/index.php" ]; then
  echo "Simple History not found at $plugin_dir" >&2
  exit 1
fi

mkdir -p "$golden"

# Dump database so we can restore after.
db_dump=$(mktemp)
cleanup() {
  wp --path="$wp_path" db import "$db_dump" --quiet 2>/dev/null || true
  rm -f "$db_dump"
}
wp --path="$wp_path" db export "$db_dump" --set-gtid-purged=OFF --quiet 2>/dev/null
trap cleanup EXIT

php "$here/golden.php" "$wp_path" > "$golden/golden.tsv" 2>/dev/null
echo "Recorded $(wc -l < "$golden/golden.tsv" | tr -d ' ') rows to $golden/golden.tsv"
