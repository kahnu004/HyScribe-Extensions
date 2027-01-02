#!/bin/sh
# SPDX-License-Identifier: AGPL-3.0-or-later
#
# Records golden data from the PHP Export All URLs plugin.
#   WP_PATH=/path/to/wordpress ./reference/golden.sh
set -eu
: "${WP_PATH:?set WP_PATH to your WordPress installation}"
here=$(cd "$(dirname "$0")" && pwd)
port=$(cd "$here/.." && pwd)
golden=$port/tests/golden
mkdir -p "$golden"
echo "Golden directory ready at $golden"
