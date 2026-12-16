#!/bin/sh
# M4 (0.2.0): play any level file — qwenban play FILE opens a list titled
# by the file name, numbered from 1, played like the built-ins. classic.xsb
# (Wiki example + 20x10 eight-box level) plays both to solved; a Boxoban
# "; N" file (boxoban-mini.xsb) works the same.
set -eu
cd "$(dirname "$0")/.."
export PATH="/usr/local/go/bin:$PATH:/home/openloop/.local/bin"

go build -o qwenban .
xdg=$(mktemp -d)
script=$(mktemp)

# keys_for SOLUTION: one openloop play key line per solution letter.
keys_for() {
	i=0
	while [ "$i" -lt "${#1}" ]; do
		c=$(printf '%s' "$1" | cut -c$((i + 1)) | tr 'A-Z' 'a-z')
		case "$c" in
		l) echo "key Left" ;;
		u) echo "key Up" ;;
		r) echo "key Right" ;;
		d) echo "key Down" ;;
		*) echo "g2-m4: bad letter $c"; exit 1 ;;
		esac
		i=$((i + 1))
	done
}

# 1. classic.xsb: the list shows the file name and the numbers; level 1 is
# the Wiki example (one Right push), Enter starts level 2, whose solution
# (solved as level20x10.xsb, the same board) plays it to solved.
sol2=$(./qwenban solve testdata/level20x10.xsb)
{
	echo "wait qwenban - Sokoban: classic.xsb levels 1-2"
	echo "expect   1   2 "
	echo "key Enter"
	echo "wait Level 1/2  moves 0  pushes 0"
	echo "key Right"
	echo "wait Solved in 1 moves, 1 pushes. Enter: next level"
	echo "key Enter"
	echo "wait Level 2/2  moves 0  pushes 0"
	keys_for "$sol2"
	echo "wait Solved in"
	echo "key q"
	echo "ended 0"
} >"$script"
openloop play --timeout 120s -- env XDG_DATA_HOME="$xdg" \
	./qwenban play testdata/classic.xsb <"$script" ||
	{ echo "g2-m4: classic.xsb did not play"; exit 1; }

# 2. A Boxoban "; N" file: the same list and play (level 1 is puzzle 0).
sol1=$(./qwenban solve testdata/unfiltered-01.xsb)
{
	echo "wait qwenban - Sokoban: boxoban-mini.xsb levels 1-2"
	echo "key Enter"
	echo "wait Level 1/2  moves 0  pushes 0"
	keys_for "$sol1"
	echo "wait Solved in"
	echo "key q"
	echo "ended 0"
} >"$script"
openloop play --timeout 60s -- env XDG_DATA_HOME="$xdg" \
	./qwenban play testdata/boxoban-mini.xsb <"$script" ||
	{ echo "g2-m4: boxoban-mini.xsb did not play"; exit 1; }

rm -rf "$xdg" "$script"
echo "g2-m4: OK"