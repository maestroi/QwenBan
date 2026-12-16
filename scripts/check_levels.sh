#!/bin/sh
# check_levels.sh — prove levels/levels.txt (embedded as game levels 1-100)
# equals puzzles 0-99 of the pinned Boxoban file, row for row.
# Usage: check_levels.sh [path-to-000.txt]   (default: download the pinned URL)
set -e

URL=https://raw.githubusercontent.com/google-deepmind/boxoban-levels/78011d8c86ad423bfb2e1005012393b4c3c24409/unfiltered/test/000.txt
here=$(cd "$(dirname "$0")/.." && pwd)

if [ $# -ge 1 ]; then
	src=$1
else
	src=$(mktemp)
	trap 'rm -f "$src"' EXIT
	echo "fetching $URL"
	curl -fsSL -o "$src" "$URL"
fi

# Puzzles 0-99 of the source: header lines kept, blank lines dropped — the
# same form levels/levels.txt is shipped in.
awk 'BEGIN{n=0} /^;/{n++; if(n>100) exit; print; next} /^$/{next} {print}' "$src" > "$src.levels1-100"

if diff -u "$src.levels1-100" "$here/levels/levels.txt"; then
	echo "check_levels: OK — levels 1-100 equal Boxoban puzzles 0-99"
else
	echo "check_levels: FAIL — levels differ from the pinned file" >&2
	exit 1
fi
