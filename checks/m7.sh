#!/bin/sh
# M7: solving shows the Solved line; Enter starts the next level with
# counters reset, and Enter after level 100 returns to the list.
set -u
cd "$(dirname "$0")/.."
tmp=$(mktemp -d); trap 'rm -rf "$tmp"' EXIT INT TERM
go build -o "$tmp/qwenban" . || exit 1
PLAY=$(command -v openloop || echo /home/openloop/.local/bin/openloop)
"$PLAY" play --size 80x24 -- "$tmp/qwenban" --level 1 <<'SCRIPT' || { echo "m7: level 1 -> 2 failed"; exit 1; }
wait Level 1/100  moves 0  pushes 0
key Up
key Up
key Up
key Up
key Down
key Down
key Down
key Right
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
key Enter
wait Level 2/100  moves 0  pushes 0
key q
ended 0
SCRIPT
"$PLAY" play --size 80x24 -- "$tmp/qwenban" --level 100 <<'SCRIPT' || { echo "m7: level 100 -> list failed"; exit 1; }
wait Level 100/100  moves 0  pushes 0
key Right
key Up
key Right
key Right
key Down
key Right
key Down
key Left
key Down
key Down
key Up
key Up
key Left
key Up
key Left
key Down
key Down
key Left
key Down
key Left
key Down
key Right
wait Solved in 22 moves, 9 pushes. Enter: next level
key Enter
wait Select a level (1-100)
key q
ended 0
SCRIPT
echo "m7: OK"
