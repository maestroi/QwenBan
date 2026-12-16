#!/bin/sh
# M5: all 100 levels real.
# Every built-in level N is puzzle N-1 of the pinned Boxoban
# unfiltered/test/000.txt (commit 78011d8) row for row; the Apache-2.0
# LICENSE ships next to the levels; the README names the source and the
# licence. The embedded file is diffed against the freshly fetched one
# and the game is asked for the boards it plays.
set -eu
cd "$(dirname "$0")/.."

URL=https://raw.githubusercontent.com/google-deepmind/boxoban-levels/78011d8c86ad423bfb2e1005012393b4c3c24409/unfiltered/test/000.txt
DIR=$(mktemp -d)
PINNED=$DIR/000.txt
i=0
until curl -sSfL -o "$PINNED" "$URL"; do
	i=$((i + 1))
	[ "$i" -lt 5 ] || { echo "m5: FAIL: cannot fetch the pinned file"; exit 1; }
	sleep 2
done
echo "m5: fetched the pinned 000.txt ($(wc -l <"$PINNED") lines)"

fail() { echo "m5: FAIL: $1"; exit 1; }

# The embedded levels are the first 100 puzzles (12 lines each) of the
# pinned file: header + 10 rows.
head -n 1200 "$PINNED" >$DIR/embedded-want.txt
if ! diff -q levels/boxoban000.txt $DIR/embedded-want.txt >/dev/null; then
	fail "levels/boxoban000.txt differs from puzzles 0-99 of the pinned file"
fi
echo "m5: levels/boxoban000.txt == puzzles 0-99 of the pinned file, row for row"

# The game itself draws those boards: levels 1 and 100 (blocked move d)
# print exactly their puzzle's rows.
BIN=$(mktemp -d)/qwenban
go build -o "$BIN" .
sed -n '2,11p' "$PINNED" >$DIR/p0.txt
sed -n '1190,1199p' "$PINNED" >$DIR/p99.txt
"$BIN" --headless --level 1 --moves d | head -n 10 | diff -q - $DIR/p0.txt >/dev/null ||
	fail "level 1 board differs from puzzle 0"
"$BIN" --headless --level 100 --moves d | head -n 10 | diff -q - $DIR/p99.txt >/dev/null ||
	fail "level 100 board differs from puzzle 99"
echo "m5: the game draws puzzle 0 as level 1 and puzzle 99 as level 100"

# The licence ships next to the levels and the README names source+licence.
[ -f levels/LICENSE ] || fail "levels/LICENSE missing"
head -n 1 levels/LICENSE | grep -qi apache || fail "levels/LICENSE is not Apache"
grep -qi 'boxoban' README.md || fail "README does not name Boxoban"
grep -Eiq 'licen[cs]e' README.md || fail "README does not name the licence"
echo "m5: levels/LICENSE present (Apache-2.0); README names Boxoban and the licence"
echo "m5: OK"