#!/bin/sh
# m5: progress survives restart — solving a level of a file, quitting and
# starting again shows "✓ best N moves" on that level; a fresh
# XDG_DATA_HOME shows no marks. Progress lives under
# $XDG_DATA_HOME/qwenban/ (default ~/.local/share/qwenban/).
set -e
cd "$(dirname "$0")/.."
export PATH=/usr/local/go/bin:$PATH
OPENLOOP=${OPENLOOP:-$HOME/.local/bin/openloop}
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
go build -o "$tmp/qwenban" .
file="$PWD/testdata/classic.xsb"
# Run 1: solve level 1 (one right push), quit.
{
	echo "wait 30s classic.xsb"
	echo "key Enter"
	echo "wait 30s Level 1/2  moves 0  pushes 0"
	echo "key Right"
	echo "wait 30s Solved in 1 moves, 1 pushes. Enter: next level"
	echo "key q"
	echo "ended"
} > "$tmp/run1"
XDG_DATA_HOME="$tmp/xdg" "$OPENLOOP" play -- "$tmp/qwenban" play "$file" < "$tmp/run1" || {
	echo "m5 FAIL: run 1 (solve and quit)"
	exit 1
}
if ! ls "$tmp/xdg/qwenban/" >/dev/null 2>&1; then
	echo "m5 FAIL: no progress file under \$XDG_DATA_HOME/qwenban/"
	exit 1
fi
# Run 2: the same file, the same XDG dir — the mark is back.
{
	echo "wait 30s classic.xsb"
	echo "expect 1/2 ✓ best 1 moves"
	echo "key q"
	echo "ended"
} > "$tmp/run2"
XDG_DATA_HOME="$tmp/xdg" "$OPENLOOP" play -- "$tmp/qwenban" play "$file" < "$tmp/run2" || {
	echo "m5 FAIL: run 2 (mark survives restart)"
	exit 1
}
# Run 3: a fresh XDG dir — no marks.
{
	echo "wait 30s classic.xsb"
	echo "absent ✓"
	echo "key q"
	echo "ended"
} > "$tmp/run3"
XDG_DATA_HOME="$tmp/xdg2" "$OPENLOOP" play -- "$tmp/qwenban" play "$file" < "$tmp/run3" || {
	echo "m5 FAIL: run 3 (fresh XDG dir has no marks)"
	exit 1
}
echo "m5 OK: solved mark survives restart under \$XDG_DATA_HOME/qwenban/; fresh dir shows none"