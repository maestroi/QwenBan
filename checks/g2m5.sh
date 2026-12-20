#!/bin/sh
# g2-M5: the hint key leads on — h marks the box to push next and names the
# push in the status line (1-based, top left); after a push h hints from the
# new position; from a position that cannot be solved any more the status
# line says "no solution from here: u undo, r restart"; u and r recover.
cd "$(dirname "$0")/.." || exit 1

OL=$(command -v openloop || echo /home/openloop/.local/bin/openloop)
TMP=/tmp/opencode
mkdir -p "$TMP"
printf '#####\n#$  #\n#  @#\n#  .#\n#####\n' > "$TMP/g2m5dead.xsb"

go build -o qwenban . || { echo "g2m5: build failed"; exit 1; }

# level 1: the first push is the box at row 8, column 6 (1-based) up; after
# the push, h leads on from the new position
printf '%s\n' \
	'wait qwenban' \
	'key Enter' \
	'wait Level 1/100  moves 0  pushes 0' \
	'key h' \
	'expect hint: push the box at row 8, column 6 up' \
	'expect #####H ###' \
	'key w' \
	'absent hint: push' \
	'expect Level 1/100  moves 1  pushes 1' \
	'key h' \
	'expect hint: push the box at row' \
	'key u' \
	'absent hint: push' \
	'key h' \
	'expect hint: push the box at row 8, column 6 up' \
	'key q' \
	'ended 0' \
	| XDG_DATA_HOME="$TMP" "$OL" play -- ./qwenban || { echo "g2m5: level 1 hint play failed"; exit 1; }

# a dead position: h says no solution from here; r restarts out of it
printf '%s\n' \
	'wait qwenban' \
	'expect qwenban - g2m5dead.xsb  levels 1-1' \
	'key Enter' \
	'wait Level 1/1  moves 0  pushes 0' \
	'key h' \
	'expect no solution from here: u undo, r restart' \
	'key r' \
	'expect Level 1/1  moves 0  pushes 0' \
	'key q' \
	'ended 0' \
	| XDG_DATA_HOME="$TMP" "$OL" play -- ./qwenban play "$TMP/g2m5dead.xsb" || { echo "g2m5: dead position play failed"; exit 1; }

# after a wrong push that leaves the level solvable, h still leads on
printf '%s\n' \
	'wait qwenban' \
	'key Enter' \
	'wait Level 1/100  moves 0  pushes 0' \
	'key w' \
	'key d' \
	'key w' \
	'expect Level 1/100  moves 3  pushes 2' \
	'key h' \
	'expect hint: push the box at row 6, column 7 up' \
	'expect ####  H###' \
	'key q' \
	'ended 0' \
	| XDG_DATA_HOME="$TMP" "$OL" play -- ./qwenban || { echo "g2m5: wrong-push hint play failed"; exit 1; }

echo "g2m5: OK"