#!/bin/sh
# M4: the level list — qwenban opens levels 1-100, arrows/W/S move the
# selection, Enter starts it, q/Esc quits leaving the terminal as it was
# (alt screen left: the pre-program screen is back, shell answers).
cd "$(dirname "$0")/.." || exit 1

OL=$(command -v openloop || echo /home/openloop/.local/bin/openloop)
go build -o qwenban . || { echo "m4: build failed"; exit 1; }

# list, navigate to level 3, start it, back with Esc, quit with q
printf '%s\n' \
	'wait qwenban' \
	'expect levels 1-100' \
	'expect   1' \
	'key Down' \
	'key Down' \
	'expect   3' \
	'key Enter' \
	'wait Level 3/100' \
	'key Escape' \
	'wait levels 1-100' \
	'expect   3' \
	'key q' \
	'ended 0' \
	'absent levels 1-100' \
	| "$OL" play -- ./qwenban || { echo "m4: openloop play failed"; exit 1; }

# Esc also quits from the list
printf '%s\n' \
	'wait qwenban' \
	'key Escape' \
	'ended 0' \
	| "$OL" play -- ./qwenban || { echo "m4: Esc quit failed"; exit 1; }

echo "m4: OK"