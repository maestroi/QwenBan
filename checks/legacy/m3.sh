#!/bin/sh
# M3 — play a level in the terminal, as a person: list → level 1 board =
# puzzle 0, arrows move/push (counters match), u undoes, r restarts, Esc back
# to the list, solved line after the known level-1 solution, Enter → next
# level, q quits leaving the terminal as it was (shell still answers).
# Driven with openloop play; exits 0 exactly when every step passes.
set -e
cd "$(dirname "$0")/../.."

go build -o qwenban .
trap 'rm -f qwenban' EXIT

# Level 1 solution (Boxoban puzzle 0): 23 moves, 15 pushes; typed as WASD.
openloop play --size 100x40 --timeout 15s -- ./qwenban <<'EOF'
wait 10s Enter play
expect >   1
key Enter
expect Level 1/100  moves 0  pushes 0
expect ##########
expect #####@####
key Up
expect Level 1/100  moves 1  pushes 1
key u
expect Level 1/100  moves 0  pushes 0
key r
expect Level 1/100  moves 0  pushes 0
key Escape
wait 10s Enter play
key Enter
expect Level 1/100  moves 0  pushes 0
type wwwwsssdwwwwdsdwawaaasd
expect Solved in 23 moves, 15 pushes. Enter: next level
key Enter
expect Level 2/100  moves 0  pushes 0
key Escape
wait 10s Enter play
key q
ended 0
type echo qwenban-terminal-ok
wait 10s qwenban-terminal-ok
EOF

echo "m3: OK"