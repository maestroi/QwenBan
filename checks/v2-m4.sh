#!/bin/sh
# M4: `h` in a level marks the box to push next (H on the board)
# and names it in the status line; hints work after the player's
# own moves and after a wrong push that still allows a solution;
# from a dead position the status reads exactly
# "no solution from here: u undo, r restart".
set -u
cd "$(dirname "$0")/.."
tmp=$(mktemp -d); trap 'rm -rf "$tmp"' EXIT INT TERM
go build -o "$tmp/qwenban" . || exit 1
PLAY=$(command -v openloop || echo /home/openloop/.local/bin/openloop)
"$PLAY" play --size 80x24 -- "$tmp/qwenban" --level 1 <<'SCRIPT' || { echo "v2-m4: hint flow failed"; exit 1; }
wait Level 1/100  moves 0  pushes 0
key h
wait hint: push the box at row 8, column 6 up
screen /tmp/qwenban-v2-m4-hint.txt
key Up
key h
wait hint: push the box at row
key Up
key Up
key Up
key Down
key Down
key Down
key Right
key h
wait hint: push the box at row
key Up
key Up
key Up
key Up
key Right
key Down
key Right
key Up
key Left
key Up
key Left
key Left
key Left
key Down
key Right
wait Solved in 23 moves, 15 pushes. Enter: next level
key q
ended 0
SCRIPT
grep -q '^#####H ###$' /tmp/qwenban-v2-m4-hint.txt \
    || { echo "v2-m4: hint box not marked H on the board"; cat /tmp/qwenban-v2-m4-hint.txt; exit 1; }
rm -f /tmp/qwenban-v2-m4-hint.txt
"$PLAY" play --size 80x24 -- "$tmp/qwenban" --level 1 <<'SCRIPT' || { echo "v2-m4: wrong-push hint failed"; exit 1; }
wait Level 1/100  moves 0  pushes 0
key Up
key Up
key h
wait hint: push the box at row
key r
key Up
key Up
key Up
key Right
key Down
key h
wait no solution from here: u undo, r restart
key u
key u
key h
wait hint: push the box at row
key q
ended 0
SCRIPT
echo "v2-m4: OK"
