#!/bin/sh
# SPDX-License-Identifier: AGPL-3.0-or-later
#
# Records golden outputs from the PHP Flexy Breadcrumb 1.3.2 plugin into
# tests/golden/*.tsv. Backs up the database before each recording and
# restores it after.
#
# Needs a WordPress install with Flexy Breadcrumb 1.3.2 installed.
#   WP_PATH=/path/to/wordpress ./golden.sh
# or:
#   ./golden.sh [/path/to/wordpress]
set -eu
here=$(cd "$(dirname "$0")" && pwd)
golden="$here/../tests/golden"
wp_path="${1:-${WP_PATH:?set WP_PATH or pass the WordPress path as an argument}}"
db_dump=$(mktemp)
trap 'rm -f "$db_dump"' EXIT

echo "Dumping database..."
wp --path="$wp_path" db export - --set-gtid-purged=OFF 2>/dev/null > "$db_dump"

mkdir -p "$golden"

for mode in activate shortcode settings; do
    echo "Recording $mode..."
    php "$here/golden.php" "$wp_path" "$mode" > "$golden/$mode.tsv"
    echo "  -> $(wc -l < "$golden/$mode.tsv") rows"
    echo "Restoring database..."
    wp --path="$wp_path" db import "$db_dump" 2>/dev/null
done

echo "Done."
