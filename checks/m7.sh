#!/bin/sh
# M7: the solved flow chains levels — the solved status line appears with
# matching counters, Enter starts the next level, --level N starts N directly.
cd "$(dirname "$0")/.." || exit 1

OL=$(command -v openloop || echo /home/openloop/.local/bin/openloop)
go build -o qwenban . || { echo "m7: build failed"; exit 1; }

# go test: a scripted solution reaches the solved line with matching counters
go test . -run 'TestHeadlessSolved' || { echo "m7: go test failed"; exit 1; }

# openloop play: solve level 1, Enter shows level 2's board
printf '%s\n' \
	'wait qwenban' \
	'key Enter' \
	'wait Level 1/100' \
	'type wwwwsssdwwwwdsdwawaaasd' \
	'wait Solved in 23 moves, 15 pushes. Enter: next level' \
	'key Enter' \
	'wait Level 2/100  moves 0  pushes 0' \
	'expect #@$    $##' \
	'key q' \
	'ended 0' \
	| "$OL" play -- ./qwenban || { echo "m7: chain to level 2 failed"; exit 1; }

# --level N starts that level directly
printf '%s\n' \
	'wait Level 7/100  moves 0  pushes 0' \
	'key q' \
	'ended 0' \
	| "$OL" play -- ./qwenban --level 7 || { echo "m7: --level 7 failed"; exit 1; }

echo "m7: OK"