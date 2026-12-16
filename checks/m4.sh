#!/bin/sh
# m4: play any level file — "qwenban play testdata/classic.xsb" opens a
# list titled by the file name with the two levels numbered 1 and 2; Enter
# opens the board (the Wiki example); solving it shows the solved line;
# level 2 of the file (20x10, eight boxes) opens too; Esc returns to the
# list; q quits cleanly.
set -e
cd "$(dirname "$0")/.."
export PATH=/usr/local/go/bin:$PATH
OPENLOOP=${OPENLOOP:-$HOME/.local/bin/openloop}
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
go build -o "$tmp/qwenban" .
{
	echo "wait 30s classic.xsb"
	echo "expect qwenban — classic.xsb"
	echo "expect   1/2"
	echo "expect   2/2"
	echo "key Enter"
	echo "wait 30s Level 1/2  moves 0  pushes 0"
	echo "expect #####"
	echo "expect #@$.#"
	echo "key Right"
	echo "wait 30s Solved in 1 moves, 1 pushes. Enter: next level"
	echo "key Enter"
	echo "wait 30s Level 2/2  moves 0  pushes 0"
	echo "expect ####################"
	echo "key Escape"
	echo "wait 30s classic.xsb"
	echo "key q"
	echo "ended"
} > "$tmp/script"
if "$OPENLOOP" play -- "$tmp/qwenban" play "$PWD/testdata/classic.xsb" < "$tmp/script"; then
	echo "m4 OK: file list (title, 1/2, 2/2), level 1 solves, level 2 opens, Esc list, quit"
	exit 0
fi
echo "m4 FAIL: openloop play steps failed"
exit 1