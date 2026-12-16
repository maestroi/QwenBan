#!/bin/sh
# m4.sh — ACCEPTANCE.md M4: all 100 Boxoban levels.
# The list holds 100 levels (driven to selection 100 with `openloop play`),
# and every level N's board equals puzzle N-1 of the pinned Boxoban file,
# row for row: each board is read out of the product itself
# (`--headless --level N --moves ""` prints the level's rows) and compared
# with the downloaded 000.txt block. Diffs must be empty.
set -e
here=$(cd "$(dirname "$0")/.." && pwd)
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
cd "$here"
go build -o "$tmp/qwenban" .
openloop=$(command -v openloop || echo /home/openloop/.local/bin/openloop)

URL=https://raw.githubusercontent.com/google-deepmind/boxoban-levels/78011d8c86ad423bfb2e1005012393b4c3c24409/unfiltered/test/000.txt
if ! curl -fsSL -o "$tmp/000.txt" "$URL"; then
	echo "m4: FAIL cannot download the pinned Boxoban file"
	exit 1
fi
# Puzzles 0-99 of the source: headers kept, blank lines dropped (11 lines each).
awk 'BEGIN{n=0} /^;/{n++; if(n>100) exit; print; next} /^$/{next} {print}' "$tmp/000.txt" > "$tmp/first100.txt"
[ "$(grep -c '' "$tmp/first100.txt")" -eq 1100 ] || { echo "m4: FAIL source file does not hold 100 puzzles"; exit 1; }

diffs=0
n=1
while [ "$n" -le 100 ]; do
	k=$((n - 1))
	sed -n "$((11 * k + 2)),$((11 * k + 11))p" "$tmp/first100.txt" > "$tmp/ref.txt"
	"$tmp/qwenban" --headless --level "$n" --moves "" | head -10 > "$tmp/board.txt"
	if ! cmp -s "$tmp/ref.txt" "$tmp/board.txt"; then
		echo "m4: FAIL level $n differs from puzzle $k of the pinned file"
		diffs=$((diffs + 1))
	fi
	n=$((n + 1))
done
[ "$diffs" -eq 0 ] || { echo "m4: FAIL $diffs level(s) differ"; exit 1; }

# The list holds all 100: walk the selection down to 100 and open it.
{
	echo "wait qwenban"
	echo "expect >   1"
	i=0
	while [ "$i" -lt 99 ]; do
		echo "key Down"
		i=$((i + 1))
	done
	echo "expect > 100"
	echo "key Enter"
	echo "expect Level 100/100  moves 0  pushes 0"
	echo "key q"
	echo "ended 0"
} > "$tmp/list.script"
"$openloop" play --size 100x40 --pace 30ms -- "$tmp/qwenban" < "$tmp/list.script" || {
	echo "m4: FAIL the list does not reach level 100"
	exit 1
}
echo "m4: OK — all 100 boards equal Boxoban puzzles 0-99 row for row; list holds 100 levels"