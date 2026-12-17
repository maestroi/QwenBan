#!/bin/sh
# M2: Levels match Boxoban — all 100 built-in levels equal puzzles 0-99
# of the pinned unfiltered/test/000.txt, row for row: the shipped
# levels/boxoban000.txt diffs against the first 1200 lines of the pinned
# file (100 "; N" headers), and the game's own drawing of level 1 and
# level 100 equals puzzle 0's and puzzle 99's rows.
set -eu
cd "$(dirname "$0")/.."

CACHE=/tmp/opencode/boxoban-pin
mkdir -p "$CACHE"
PINNED=$CACHE/000.txt
URL='https://raw.githubusercontent.com/google-deepmind/boxoban-levels/78011d8c86ad423bfb2e1005012393b4c3c24409/unfiltered/test/000.txt'
if [ ! -s "$PINNED" ]; then
	if ! curl -sSfL --max-time 60 -o "$PINNED" "$URL" 2>/dev/null; then
		for alt in /tmp/opencode/boxoban/000.txt /tmp/opencode/qb1/000.txt; do
			if [ -s "$alt" ]; then
				cp "$alt" "$PINNED"
				break
			fi
		done
	fi
fi
[ -s "$PINNED" ] || { echo "m2: FAIL: no pinned 000.txt (fetch failed, no cache)"; exit 1; }

head -1200 "$PINNED" > "$CACHE/first100.txt"
if ! diff -q "$CACHE/first100.txt" levels/boxoban000.txt > "$CACHE/diff.out" 2>&1; then
	echo "m2: FAIL: levels/boxoban000.txt differs from the pinned puzzles 0-99:"
	cat "$CACHE/diff.out"
	exit 1
fi
headers=$(grep -c '^; ' "$CACHE/first100.txt")
[ "$headers" = 100 ] || { echo "m2: FAIL: $headers headers in the first 1200 lines, want 100"; exit 1; }
echo "m2: levels/boxoban000.txt = puzzles 0-99 of the pinned 000.txt, row for row (100 headers)"

BIN=$(mktemp -d)/qwenban
go build -o "$BIN" .
for pair in "1 0" "100 99"; do
	set -- $pair
	lv=$1
	pz=$2
	awk -v want="; $pz" '
	  $0 == want { inside = 1; next }
	  inside {
	    if ($0 ~ /^[#@$*.+ ]+$/) { print; count++; if (count == 10) exit }
	    else exit
	  }
	' "$PINNED" > "$CACHE/p$pz.txt"
	got=$("$BIN" --headless --level "$lv" --moves '' | head -10)
	want=$(cat "$CACHE/p$pz.txt")
	if [ "$got" != "$want" ]; then
		echo "m2: FAIL: level $lv drawn rows differ from puzzle $pz"
		exit 1
	fi
	echo "m2: level $lv drawn == puzzle $pz rows"
done
echo "m2: OK"