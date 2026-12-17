#!/bin/sh
# M6: Undo and restart — u undoes the last move (a push is undone with
# the box), as often as moves were made; r restarts; both still work
# after the level is solved. Driven with openloop play.
set -eu
cd "$(dirname "$0")/.."

BIN=$(mktemp -d)/qwenban
go build -o "$BIN" .

OPENLOOP=/home/openloop/.local/bin/openloop
[ -x "$OPENLOOP" ] || OPENLOOP=$(command -v openloop)

"$OPENLOOP" play --size 100x40 -- "$BIN" --level 1 <<'EOF'
wait Level 1/100  moves 0  pushes 0
key Up
expect Level 1/100  moves 1  pushes 1
key u
expect Level 1/100  moves 0  pushes 0
expect #####$ ###
key Up Up
expect Level 1/100  moves 2  pushes 2
key u u
expect Level 1/100  moves 0  pushes 0
key Up Up Up Up Down Down Down Right Up Up Up Up Right Down Right Up Left Up Left Left Left Down Right
expect Solved in 23 moves, 15 pushes. Enter: next level
key u
expect Level 1/100  moves 22  pushes 14
key r
expect Level 1/100  moves 0  pushes 0
expect #####@####
key q
ended
EOF
echo "m6: u undoes moves and pushes (box comes back), r restarts, both after solving too"
echo "m6: OK"