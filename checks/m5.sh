#!/bin/sh
# M5: a level plays to solved: board with the standard characters,
# status and key lines, blocked moves count nothing, pushes move the
# box, u undoes, r restarts (both after solving), the solved line reads
# "Solved in M moves, P pushes. Enter: next level", Enter goes to the
# next level; a real solution ends in "solved" headless.
cd "$(dirname "$0")/.." || exit 1

go build -o qwenban . || exit 1
status=0

# The Boxoban puzzle 0 solution (BFS-verified), pushes upper case.
sol=UUUUdddrUUUURdrUlULLLdR
last=$(./qwenban --headless --level 1 --moves "$sol" | tail -1)
[ "$last" = solved ] || { echo "m5: headless solution gave $last, want solved"; status=1; }

# TUI: push, blocked move, undo, restart, full solve, next level.
openloop play --size 100x40 -- ./qwenban --level 1 <<'PLAY'
wait Level 1/100  moves 0  pushes 0
expect arrows/WASD move  u undo  r restart  Esc list  q quit
key Up
expect moves 1  pushes 1
key Left
expect moves 1  pushes 1
key u
expect moves 0  pushes 0
key r
expect moves 0  pushes 0
key Up Up Up Up Down Down Down Right Up Up Up Up Right Down Right Up Left Up Left Left Left Down Right
wait Solved in 23 moves, 15 pushes. Enter: next level
key Enter
wait Level 2/100  moves 0  pushes 0
key q
ended
PLAY
[ $? -eq 0 ] || status=1

rm -f qwenban
exit $status