#!/bin/sh
# M5 (0.2.0): progress survives restart — solve level 1 of classic.xsb,
# quit, relaunch: the list marks it ✓ and the detail line reads best 1
# move; the per-file store sits in $XDG_DATA_HOME/qwenban/.
set -eu
cd "$(dirname "$0")/.."
export PATH="/usr/local/go/bin:$PATH:/home/openloop/.local/bin"

go build -o qwenban .
xdg=$(mktemp -d)
script=$(mktemp)

# 1. Solve level 1 (the Wiki example: one Right push) and quit.
{
	echo "wait qwenban - Sokoban: classic.xsb levels 1-2"
	echo "key Enter"
	echo "wait Level 1/2  moves 0  pushes 0"
	echo "key Right"
	echo "wait Solved in 1 moves, 1 pushes. Enter: next level"
	echo "key q"
	echo "ended 0"
} >"$script"
openloop play --timeout 30s -- env XDG_DATA_HOME="$xdg" \
	./qwenban play testdata/classic.xsb <"$script" ||
	{ echo "g2-m5: solving level 1 failed"; exit 1; }

# 2. The store is per level file, in $XDG_DATA_HOME/qwenban/.
ls "$xdg/qwenban/" | grep -q 'classic.xsb' ||
	{ echo "g2-m5: no per-file store in $xdg/qwenban:"; ls "$xdg/qwenban/"; exit 1; }
grep -q '"moves": 1' "$xdg/qwenban/"*classic* ||
	{ echo "g2-m5: store lacks the best result"; cat "$xdg/qwenban/"*classic*; exit 1; }

# 3. Relaunch: the mark and the best are there (level 1 selected shows it).
{
	echo "wait ✓ 1"
	echo "expect ✓ 1: best 1 moves"
	echo "key q"
	echo "ended 0"
} >"$script"
openloop play --timeout 30s -- env XDG_DATA_HOME="$xdg" \
	./qwenban play testdata/classic.xsb <"$script" ||
	{ echo "g2-m5: marks did not survive the restart"; exit 1; }

# 4. A different level file keeps its own (empty) progress: the built-in
# list shows no marks (its own store is untouched by the file's run).
{
	echo "wait qwenban - Sokoban: levels 1-100"
	echo "absent ✓"
	echo "key q"
	echo "ended 0"
} >"$script"
openloop play --timeout 30s -- env XDG_DATA_HOME="$xdg" \
	./qwenban <"$script" ||
	{ echo "g2-m5: built-in list shows marks it should not have"; exit 1; }

rm -rf "$xdg" "$script"
echo "g2-m5: OK"