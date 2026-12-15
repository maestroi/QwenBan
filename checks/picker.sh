#!/bin/sh
# picker — the built-in level list opens at level 1 with a visible cursor on a
# short (60x20) screen, and Down moves the selection (screen changes). The list
# frame must fit the screen height: a fixed 30-row window scrolls its top rows
# off a 20-row terminal (frozen 12-30 window, no visible selection).
# Fails until the picker fix lands.
set -eu
cd "$(dirname "$0")/.."
go build -o qwenban . || { echo "picker FAIL: go build"; exit 1; }

printf 'sleep 0.5\nscreen /tmp/opencode/p0.txt\nkey Down\nscreen /tmp/opencode/p1.txt\nkey q\nended\n' |
	/home/openloop/.local/bin/openloop play --size 60x20 -- ./qwenban || {
	echo "picker FAIL: openloop play steps failed"; exit 1; }

grep -Eq '^ *[>]? *1 *$' /tmp/opencode/p0.txt || {
	echo "picker FAIL: level 1 not visible on open (window frozen?)"; exit 1; }
if cmp -s /tmp/opencode/p0.txt /tmp/opencode/p1.txt; then
	echo "picker FAIL: Down did not change the screen (selection frozen?)"
	exit 1
fi

echo "picker OK"