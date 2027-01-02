#!/bin/sh
# SPDX-License-Identifier: AGPL-3.0-or-later
#
# Records golden data from the PHP Simple History plugin for comparison
# with the Go port. Requires a WordPress installation with Simple History
# 5.39.1 activated.
#
# Usage:
#   WP_PATH=/path/to/wordpress ./reference/golden.sh
#
# Output goes to tests/golden/.
set -eu

: "${WP_PATH:?set WP_PATH to your WordPress installation}"

here=$(cd "$(dirname "$0")" && pwd)
root=$(cd "$here/.." && pwd)
out="$root/tests/golden"
mkdir -p "$out"

php "$here/golden.php" "$WP_PATH" "$out"
echo "Golden data written to $out"
