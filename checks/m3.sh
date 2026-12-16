#!/bin/sh
# M3: play level 1 — the board is drawn 10x10 with the standard
# characters, the status and hint lines read as specified; a push moves
# the box and counts a move and a push; a move into a wall does nothing.
set -e
cd "$(dirname "$0")/.."
go build -o qwenban .
openloop play -- ./qwenban --level 1 <<'EOF'
wait 10s Level 1/100  moves 0  pushes 0
expect ##########
expect ###    . #
expect ## .   $.#
expect ##    .$ #
expect #####    #
expect ####   ###
expect ##### $###
expect #####$ ###
expect #####@####
expect arrows/WASD move  u undo  r restart  Esc list  q quit
key Up
wait 10s Level 1/100  moves 1  pushes 1
expect #####@ ###
expect #####$$###
key Left
wait 10s Level 1/100  moves 1  pushes 1
expect #####@ ###
key Down
wait 10s Level 1/100  moves 2  pushes 1
expect #####@####
key q
ended 10s 0
EOF
echo "m3: ok"