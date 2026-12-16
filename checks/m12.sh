#!/bin/sh
# M5: progress survives a restart: solving level 1 of t.xsb through
# play records its best; the next run marks the level "best 1 moves"
# in the list, and the data lives in $XDG_DATA_HOME/qwenban.
set -e
cd "$(dirname "$0")/.."
go build -o qwenban .
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
printf '#####\n#@$.#\n#####\n' > "$tmp/t.xsb"
{
	echo "wait 10s t.xsb - level list"
	echo "key Enter"
	echo "wait 10s Level 1/1  moves 0  pushes 0"
	echo "key Right"
	echo "wait 10s Solved in 1 moves, 1 pushes. Enter: next level"
	echo "key q"
	echo "ended 10s 0"
} > "$tmp/s1"
openloop play -- env XDG_DATA_HOME="$tmp/xdg" ./qwenban play "$tmp/t.xsb" < "$tmp/s1"
[ -f "$tmp/xdg/qwenban/progress.json" ] || { echo "m12: $tmp/xdg/qwenban/progress.json missing"; exit 1; }
{
	echo "wait 10s t.xsb - level list"
	echo "expect best 1 moves"
	echo "key q"
	echo "ended 10s 0"
} > "$tmp/s2"
openloop play -- env XDG_DATA_HOME="$tmp/xdg" ./qwenban play "$tmp/t.xsb" < "$tmp/s2"
echo "m12: ok"