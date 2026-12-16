#!/bin/sh
# M4 — the hint key leads to the goal: on built-in level 1, h marks the box
# the solver would push next on the board (&) and names the push on the status
# line (rows/cols 1-based, top left); following the hints from the start solves
# the level (35 moves, 13 pushes — the solver's own route, not the known
# 23/15 one); after a wrong-but-solvable push h still leads to a solution
# (37 moves, 13 pushes); a position the solver calls unsolvable says
# "no solution from here: u undo, r restart". The key sequences were generated
# by running the solver itself over level 1 (throwaway in-repo tool, removed
# before commit) and replayed move-for-move through the engine. Driven with
# openloop play; exits 0 exactly when every step passes.
set -e
cd "$(dirname "$0")/.."

go build -o qwenban .
trap 'rm -f qwenban' EXIT

openloop play --size 100x40 --timeout 15s -- ./qwenban --level 1 <<'EOF'
wait 10s Level 1/100  moves 0  pushes 0
key h
expect hint: push the box at row 8, column 6 up
expect ####& ###
type w
key h
expect hint: push the box at row 7, column 6 up
type w
key h
expect hint: push the box at row 6, column 6 up
type w
key h
expect hint: push the box at row 3, column 8 right
type dwwwd
key h
expect hint: push the box at row 4, column 8 up
type assdw
key h
expect hint: push the box at row 3, column 8 up
type w
key h
expect hint: push the box at row 5, column 6 up
type ssasaw
key h
expect hint: push the box at row 4, column 6 up
type w
key h
expect hint: push the box at row 3, column 6 left
type dwa
key h
expect hint: push the box at row 3, column 5 left
type a
key h
expect hint: push the box at row 7, column 7 up
type sdssssdw
key h
expect hint: push the box at row 6, column 7 up
type w
key h
expect hint: push the box at row 5, column 7 up
type w
expect Solved in 35 moves, 13 pushes. Enter: next level
key r
wait 10s Level 1/100  moves 0  pushes 0
type wwsdw
key h
expect hint: push the box at row 6, column 6 up
type aw
key h
expect hint: push the box at row 5, column 6 up
type w
key h
expect hint: push the box at row 3, column 8 right
type dwwd
key h
expect hint: push the box at row 4, column 6 up
type assaw
key h
expect hint: push the box at row 3, column 6 left
type dwa
key h
expect hint: push the box at row 3, column 5 left
type a
key h
expect hint: push the box at row 4, column 8 up
type sdsddw
key h
expect hint: push the box at row 3, column 8 up
type w
key h
expect hint: push the box at row 6, column 7 up
type ssaassdw
key h
expect hint: push the box at row 5, column 7 up
type w
expect Solved in 37 moves, 13 pushes. Enter: next level
key r
wait 10s Level 1/100  moves 0  pushes 0
type wwwwwwswdwaa
key h
expect no solution from here: u undo, r restart
key q
ended 0
type echo qwenban-hint-ok
wait 10s qwenban-hint-ok
EOF

echo "m4: OK"