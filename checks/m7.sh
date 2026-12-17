#!/bin/sh
# M7: Solved, next level — solving level 1 shows `Solved in M moves,
# P pushes. Enter: next level`; Enter starts the next level; --level N
# starts N directly; after level 100, Enter goes back to the list.
# Driven with openloop play.
set -eu
cd "$(dirname "$0")/.."

BIN=$(mktemp -d)/qwenban
go build -o "$BIN" .

OPENLOOP=/home/openloop/.local/bin/openloop
[ -x "$OPENLOOP" ] || OPENLOOP=$(command -v openloop)

"$OPENLOOP" play --size 100x40 -- "$BIN" --level 1 <<'EOF'
wait Level 1/100  moves 0  pushes 0
key Up Up Up Up Down Down Down Right Up Up Up Up Right Down Right Up Left Up Left Left Left Down Right
expect Solved in 23 moves, 15 pushes. Enter: next level
key Enter
expect Level 2/100  moves 0  pushes 0
key q
ended
EOF
echo "m7: level 1 solved, Enter starts level 2"

"$OPENLOOP" play --size 100x40 -- "$BIN" --level 42 <<'EOF'
wait Level 42/100  moves 0  pushes 0
key q
ended
EOF
echo "m7: --level 42 starts level 42 directly"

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
echo "m7: level 100 solved, Enter back to the list with > 100"
echo "m7: OK"