#!/bin/sh
# g2-M7: progress survives quit — solving a level marks it with ✓ and its
# best (best 23 moves) in the list, the same after restarting qwenban; the
# data lives in $XDG_DATA_HOME/qwenban/ (per level file); removing the
# directory makes the marks vanish.
cd "$(dirname "$0")/.." || exit 1

OL=$(command -v openloop || echo /home/openloop/.local/bin/openloop)
TMP=/tmp/opencode/g2m7
rm -rf "$TMP"
mkdir -p "$TMP"

go build -o qwenban . || { echo "g2m7: build failed"; exit 1; }

# solve built-in level 1 (23 moves, 15 pushes) and quit
printf '%s\n' \
	'wait qwenban' \
	'key Enter' \
	'wait Level 1/100  moves 0  pushes 0' \
	'type wwwwsssdwwwwdsdwawaaasd' \
	'wait Solved in 23 moves, 15 pushes' \
	'key q' \
	'ended 0' \
	| XDG_DATA_HOME="$TMP" "$OL" play -- ./qwenban || { echo "g2m7: solve run failed"; exit 1; }

# the progress file lives under $XDG_DATA_HOME/qwenban/
[ -d "$TMP/qwenban" ] || { echo "g2m7: $TMP/qwenban missing"; exit 1; }

# restarting shows the same marks
printf '%s\n' \
	'wait qwenban' \
	'expect ✓ best 23 moves' \
	'key q' \
	'ended 0' \
	| XDG_DATA_HOME="$TMP" "$OL" play -- ./qwenban || { echo "g2m7: restart marks failed"; exit 1; }

# progress is per level file: solving t.xsb does not mark the built-in list
printf '#####\n#@$.#\n#####\n' > "$TMP/t.xsb"
printf '%s\n' \
	'wait qwenban' \
	'key Enter' \
	'wait Level 1/1  moves 0  pushes 0' \
	'key Right' \
	'wait Solved in 1 moves' \
	'key q' \
	'ended 0' \
	| XDG_DATA_HOME="$TMP" "$OL" play -- ./qwenban play "$TMP/t.xsb" || { echo "g2m7: file solve failed"; exit 1; }
printf '%s\n' \
	'wait qwenban' \
	'expect ✓ best 1 moves' \
	'key q' \
	'ended 0' \
	| XDG_DATA_HOME="$TMP" "$OL" play -- ./qwenban play "$TMP/t.xsb" || { echo "g2m7: file marks failed"; exit 1; }
printf '%s\n' \
	'wait qwenban' \
	'expect ✓ best 23 moves' \
	'absent ✓ best 1 moves' \
	'key q' \
	'ended 0' \
	| XDG_DATA_HOME="$TMP" "$OL" play -- ./qwenban || { echo "g2m7: built-in list not separate"; exit 1; }

# removing the data directory makes the marks vanish
rm -rf "$TMP"
printf '%s\n' \
	'wait qwenban' \
	'absent ✓' \
	'key q' \
	'ended 0' \
	| XDG_DATA_HOME="$TMP" "$OL" play -- ./qwenban || { echo "g2m7: marks survived rm"; exit 1; }

echo "g2m7: OK"