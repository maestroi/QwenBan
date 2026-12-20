#!/bin/sh
# M5: interactive level 1 draws the board, status and help lines; an
# arrow pushes and counts, a WASD walk counts, and a wall move (a)
# changes nothing.
set -u
cd "$(dirname "$0")/.."
tmp=$(mktemp -d); trap 'rm -rf "$tmp"' EXIT INT TERM
go build -o "$tmp/qwenban" . || exit 1
PLAY=$(command -v openloop || echo /home/openloop/.local/bin/openloop)
"$PLAY" play --size 80x24 -- "$tmp/qwenban" --level 1 <<'SCRIPT' || { echo "m5: openloop play failed"; exit 1; }
wait Level 1/100  moves 0  pushes 0
expect arrows/WASD move  u undo  r restart  Esc list  q quit
expect ##########
key Up
wait moves 1  pushes 1
key a
sleep 0.5
screen /tmp/qwenban-m5-screen.txt
key d
wait moves 2  pushes 1
key q
ended 0
SCRIPT
grep -q 'Level 1/100  moves 1  pushes 1' /tmp/qwenban-m5-screen.txt \
    || { echo "m5: wall move changed counters (screen:)"; cat /tmp/qwenban-m5-screen.txt; exit 1; }
rm -f /tmp/qwenban-m5-screen.txt
echo "m5: OK"
