#!/bin/sh
# M6: u undoes the last move (a push undoes the box too) as many times as
# moves were made; r restarts; both keep working after solved.
cd "$(dirname "$0")/.." || exit 1

OL=$(command -v openloop || echo /home/openloop/.local/bin/openloop)
go build -o qwenban . || { echo "m6: build failed"; exit 1; }
TMP=/tmp/opencode
mkdir -p "$TMP"

# undo returns the screen exactly to the pre-move one; restart resets it too
printf '%s\n' \
	'wait qwenban' \
	'key Enter' \
	'wait Level 1/100' \
	"screen $TMP/m6pre.txt" \
	'key w' \
	'expect moves 1  pushes 1' \
	'key u' \
	'expect moves 0  pushes 0' \
	"screen $TMP/m6undo.txt" \
	'key w' \
	'key w' \
	'key r' \
	'expect moves 0  pushes 0' \
	"screen $TMP/m6restart.txt" \
	'key q' \
	'ended 0' \
	| "$OL" play -- ./qwenban || { echo "m6: openloop play failed"; exit 1; }

diff -q "$TMP/m6pre.txt" "$TMP/m6undo.txt" > /dev/null || { echo "m6: undo screen != pre-move screen"; exit 1; }
diff -q "$TMP/m6pre.txt" "$TMP/m6restart.txt" > /dev/null || { echo "m6: restart screen != start screen"; exit 1; }

# undo and restart still work after the level is solved
printf '%s\n' \
	'wait qwenban' \
	'key Enter' \
	'wait Level 1/100' \
	'type wwwwsssdwwwwdsdwawaaasd' \
	'wait Solved in 23 moves, 15 pushes' \
	'key u' \
	'expect moves 22  pushes 14' \
	'key r' \
	'expect moves 0  pushes 0' \
	'key q' \
	'ended 0' \
	| "$OL" play -- ./qwenban || { echo "m6: post-solve undo/restart failed"; exit 1; }

echo "m6: OK"