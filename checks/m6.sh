#!/bin/sh
# M6: play a level to solved — the status line `Level N/100  moves M
# pushes P` and the key legend are on screen; the board matches the
# level's rows; moves count, a push counts; u undoes the last push with
# the box and r restarts, both after solving too; the solved line
# `Solved in M moves, P pushes. Enter: next level` appears and Enter
# starts the next level — after level 100, back to the list. Driven
# with openloop play.
set -eu
cd "$(dirname "$0")/.."

BIN=$(mktemp -d)/qwenban
go build -o "$BIN" .

OPENLOOP=/home/openloop/.local/bin/openloop
[ -x "$OPENLOOP" ] || OPENLOOP=$(command -v openloop)

"$OPENLOOP" play --size 100x40 -- "$BIN" --level 1 <<'EOF'
wait Level 1/100  moves 0  pushes 0
expect arrows/WASD move  u undo  r restart  Esc list  q quit
expect #####@####
key Up
expect Level 1/100  moves 1  pushes 1
key u
expect Level 1/100  moves 0  pushes 0
key Up Up Up Up Down Down Down Right Up Up Up Up Right Down Right Up Left Up Left Left Left Down Right
expect Solved in 23 moves, 15 pushes. Enter: next level
key u
expect Level 1/100  moves 22  pushes 14
key Up Up Up Up Down Down Down Right Up Up Up Up Right Down Right Up Left Up Left Left Left Down Right
expect Solved in 23 moves, 15 pushes. Enter: next level
key r
expect Level 1/100  moves 0  pushes 0
key Up Up Up Up Down Down Down Right Up Up Up Up Right Down Right Up Left Up Left Left Left Down Right
expect Solved in 23 moves, 15 pushes. Enter: next level
key Enter
expect Level 2/100  moves 0  pushes 0
key q
ended
EOF
echo "m6: level 1 played to solved, undone, restarted, replayed, on to level 2"

# Level 100 solved: Enter goes back to the list, level 100 selected.
"$OPENLOOP" play --size 100x40 -- "$BIN" --level 100 <<'EOF'
wait Level 100/100  moves 0  pushes 0
key Right Up Right Right Down Right Down Left Down Down Up Up Left Up Left Down Down Left Down Left Down Right
expect Solved in 22 moves, 9 pushes. Enter: next level
key Enter
expect Boxoban levels 1-100
expect > 100
key q
ended
EOF
echo "m6: level 100 solved, Enter back to the list with > 100"
echo "m6: OK"