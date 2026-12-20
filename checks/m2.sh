#!/bin/sh
# M2: the 100 built-in levels are the Boxoban levels they claim: level N is
# puzzle N-1 of the pinned unfiltered/test/000.txt, row for row, 10x10, four
# boxes and four goals; the Apache-2.0 LICENSE ships next to the levels and
# the README names the source.
cd "$(dirname "$0")/.." || exit 1

BASE=https://raw.githubusercontent.com/google-deepmind/boxoban-levels/78011d8c86ad423bfb2e1005012393b4c3c24409
TMP=$(mktemp -d)
trap 'rm -rf "$TMP"' EXIT

curl -sfL -o "$TMP/000.txt" "$BASE/unfiltered/test/000.txt" || { echo "m2: cannot fetch pinned levels"; exit 1; }
curl -sfL -o "$TMP/LICENSE" "$BASE/LICENSE" || { echo "m2: cannot fetch pinned LICENSE"; exit 1; }

go build -o qwenban . || { echo "m2: build failed"; exit 1; }

i=0
while [ $i -lt 100 ]; do
	# the puzzle's rows from the pinned file
	awk -v want="$i" '
		/^; / { cur = $2 + 0; on = (cur == want); next }
		on && NF { print }
	' "$TMP/000.txt" > "$TMP/puzzle.txt"
	rows=$(wc -l < "$TMP/puzzle.txt")
	if [ "$rows" -ne 10 ]; then
		echo "m2: puzzle $i has $rows rows, want 10"
		exit 1
	fi
	boxes=$(grep -o '\$' "$TMP/puzzle.txt" | wc -l)
	goals=$(grep -o '\.' "$TMP/puzzle.txt" | wc -l)
	if [ "$boxes" -ne 4 ] || [ "$goals" -ne 4 ]; then
		echo "m2: puzzle $i has $boxes boxes / $goals goals, want 4/4"
		exit 1
	fi
	# what the game itself prints for level i+1, untouched
	./qwenban --headless --level "$((i + 1))" --moves "" | head -10 > "$TMP/game.txt"
	if ! diff -q "$TMP/puzzle.txt" "$TMP/game.txt" > /dev/null; then
		echo "m2: level $((i + 1)) differs from puzzle $i:"
		diff "$TMP/puzzle.txt" "$TMP/game.txt" | head -5
		exit 1
	fi
	i=$((i + 1))
done

# the shipped LICENSE is the pinned Apache-2.0 one
if ! diff -q levels/LICENSE "$TMP/LICENSE" > /dev/null; then
	echo "m2: levels/LICENSE differs from the pinned LICENSE"
	exit 1
fi
grep -qi 'apache' levels/LICENSE || { echo "m2: levels/LICENSE is not Apache-2.0"; exit 1; }

# README names the source
grep -qi boxoban README.md || { echo "m2: README does not name the Boxoban source"; exit 1; }

echo "m2: OK (100 levels match the pinned file, LICENSE shipped, README names the source)"