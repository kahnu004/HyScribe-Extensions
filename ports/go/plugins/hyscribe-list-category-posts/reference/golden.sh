#!/bin/sh
# SPDX-License-Identifier: AGPL-3.0-or-later
#
# Records golden outputs from the PHP List Category Posts plugin into
# tests/golden/*.tsv. Backs up the database before each recording and
# restores it after.
set -eu
here=$(cd "$(dirname "$0")" && pwd)
wp_path="${1:-${WP_PATH:?set WP_PATH or pass the WordPress path as an argument}}"
golden_dir="$here/../tests/golden"
db_dump=$(mktemp)
trap 'rm -f "$db_dump"' EXIT

echo "Dumping database..."
wp --path="$wp_path" db export - --set-gtid-purged=OFF 2>/dev/null > "$db_dump"

mkdir -p "$golden_dir"

for mode in activate shortcode link; do
    echo "Recording $mode..."
    php "$here/golden.php" "$wp_path" "$mode" > "$golden_dir/$mode.tsv"
    echo "  -> $(wc -l < "$golden_dir/$mode.tsv") rows"
    echo "Restoring database..."
    wp --path="$wp_path" db import "$db_dump" 2>/dev/null
done

echo "Done."
