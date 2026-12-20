#!/bin/sh
# M5: the board draws with the standard characters and a status line plus key
# line; moves push boxes; walls and boxes block with no move counted.
cd "$(dirname "$0")/.." || exit 1

OL=$(command -v openloop || echo /home/openloop/.local/bin/openloop)
go build -o qwenban . || { echo "m5: build failed"; exit 1; }

printf '%s\n' \
	'wait qwenban' \
	'key Enter' \
	'wait Level 1/100  moves 0  pushes 0' \
	'expect arrows/WASD move  u undo  r restart  Esc list  q quit' \
	# untouched board: player boxed-in row and the standard chars
	'expect #####@####' \
	'expect ##### $###' \
	'expect ###    . #' \
	# one up-move pushes the box at (7,5) to (6,5): row 6 gains a second box
	'key w' \
	'expect Level 1/100  moves 1  pushes 1' \
	'expect #####$$###' \
	# left of the player is a wall: blocked, no move counted
	'key a' \
	'expect Level 1/100  moves 1  pushes 1' \
	# a free floor move counts
	'key d' \
	'expect Level 1/100  moves 2  pushes 1' \
	'key q' \
	'ended 0' \
	| "$OL" play -- ./qwenban || { echo "m5: openloop play failed"; exit 1; }

echo "m5: OK"