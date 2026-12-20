#!/bin/sh
# M6: solve level 1 with arrow keys, undo the last push (box returns),
# push again to the solved line, then restart to moves 0 pushes 0.
# Undo/restart are exercised after solving.
set -u
cd "$(dirname "$0")/.."
tmp=$(mktemp -d); trap 'rm -rf "$tmp"' EXIT INT TERM
go build -o "$tmp/qwenban" . || exit 1
PLAY=$(command -v openloop || echo /home/openloop/.local/bin/openloop)
"$PLAY" play --size 80x24 -- "$tmp/qwenban" --level 1 <<'SCRIPT' || { echo "m6: openloop play failed"; exit 1; }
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
key u
wait Level 1/100  moves 22  pushes 14
key u
wait Level 1/100  moves 21  pushes 14
key Down
key Right
wait Solved in 23 moves, 15 pushes. Enter: next level
key r
wait Level 1/100  moves 0  pushes 0
key q
ended 0
SCRIPT
echo "m6: OK"
