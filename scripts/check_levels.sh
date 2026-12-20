#!/bin/sh
# check_levels.sh - compare all 100 levels shipped by qwenban (headless mode)
# row for row against the pinned Boxoban file from REFERENCES.md.
#
# Usage: sh scripts/check_levels.sh [path-to-qwenban]
set -eu

cd "$(dirname "$0")/.."
PATH="/usr/local/go/bin:$PATH"
export PATH

URL="https://raw.githubusercontent.com/google-deepmind/boxoban-levels/78011d8c86ad423bfb2e1005012393b4c3c24409/unfiltered/test/000.txt"

tmp="$(mktemp -d)"
trap 'rm -rf "$tmp"' EXIT HUP INT TERM

if [ "$#" -ge 1 ]; then
	bin="$1"
else
	bin="$tmp/qwenban"
	go build -o "$bin" .
fi

if ! curl -fsSL --retry 2 -o "$tmp/ref.txt" "$URL"; then
	echo "check_levels: could not download $URL" >&2
	exit 1
fi

mkdir -p "$tmp/p"
# Split puzzles 0..99 (header `; N` plus the following 10 rows) into files.
awk -v dir="$tmp/p" '
	/^;/ { n = $2 + 0; seen = 1; next }
	seen && n >= 0 && n < 100 {
		if ($0 != "") {
			count[n]++
			if (count[n] <= 10) print $0 > (dir "/" n ".txt")
		}
	}
' "$tmp/ref.txt"

i=1
while [ "$i" -le 100 ]; do
	ref="$tmp/p/$((i - 1)).txt"
	if [ ! -f "$ref" ] || [ "$(wc -l < "$ref" | tr -d ' ')" -ne 10 ]; then
		echo "check_levels: reference puzzle $((i - 1)) missing or not 10 rows" >&2
		exit 1
	fi
	"$bin" --headless --level "$i" --moves "" > "$tmp/out.txt"
	if [ "$(tail -n 1 "$tmp/out.txt")" != "not solved" ]; then
		echo "check_levels: level $i: last line is not 'not solved'" >&2
		tail -n 1 "$tmp/out.txt" >&2
		exit 1
	fi
	head -n 10 "$tmp/out.txt" > "$tmp/got.txt"
	if ! diff -u "$ref" "$tmp/got.txt"; then
		echo "check_levels: level $i does not match puzzle $((i - 1))" >&2
		exit 1
	fi
	i=$((i + 1))
done

echo "check_levels: all 100 levels match the pinned Boxoban file"
