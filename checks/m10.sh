#!/bin/sh
# M3: the hint key leads to a win: on the deadlock-designed level
# (####/#@ #/#$ #/#. #/####) h marks the box and names the push
# (row 3, column 2, down); walking around and pushing the box up into
# the corner makes the position unsolvable — h then says so, and u
# followed by h hints again.
set -e
cd "$(dirname "$0")/.."
go build -o qwenban .
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
printf '####\n#@ #\n#$ #\n#. #\n####\n' > "$tmp/hint.xsb"
{
	echo "wait 10s hint.xsb - level list"
	echo "key Enter"
	echo "wait 10s Level 1/1  moves 0  pushes 0"
	echo "key h"
	echo "wait 10s hint: push the box at row 3, column 2 down"
	echo "expect #B #"
	echo "key Right"
	echo "key Down"
	echo "key Down"
	echo "key Left"
	echo "key Up"
	echo "wait 10s Level 1/1  moves 5  pushes 1"
	echo "key h"
	echo "wait 10s no solution from here: u undo, r restart"
	echo "key u"
	echo "wait 10s Level 1/1  moves 4  pushes 0"
	echo "key h"
	echo "wait 10s hint: push the box at row 3, column 2 down"
	echo "expect #B #"
	echo "key q"
	echo "ended 10s 0"
} > "$tmp/script"
openloop play -- env XDG_DATA_HOME="$tmp/xdg" ./qwenban play "$tmp/hint.xsb" < "$tmp/script"
echo "m10: ok"