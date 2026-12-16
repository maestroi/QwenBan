#!/bin/sh
# m2.sh — ACCEPTANCE.md M2: one level plays.
# Driven like a person with `openloop play`: the list shows levels 1-100
# with one selected, Enter opens level 1 with a 10x10 board and the status
# line `Level 1/100  moves 0  pushes 0`; a direction key shifts @ (level 1
# starts with a wall below and a pushable box above — puzzle 0 of Boxoban);
# a move into a wall changes nothing. Screen captures prove the wall move
# left the board byte-identical and the push changed it.
set -e
here=$(cd "$(dirname "$0")/.." && pwd)
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
cd "$here"
go build -o "$tmp/qwenban" .
openloop=$(command -v openloop || echo /home/openloop/.local/bin/openloop)

cat > "$tmp/play.script" <<EOF
wait qwenban
expect qwenban - Sokoban, Boxoban levels 1-100
expect >   1
key Down
expect >   2
key Up
expect >   1
key Enter
expect Level 1/100  moves 0  pushes 0
expect ##########
screen $tmp/l1-enter.txt
key Down
expect Level 1/100  moves 0  pushes 0
screen $tmp/l1-wall.txt
key Up
expect Level 1/100  moves 1  pushes 1
screen $tmp/l1-push.txt
key q
ended 0
EOF

"$openloop" play --size 100x40 --pace 60ms -- "$tmp/qwenban" < "$tmp/play.script" || {
	echo "m2: FAIL openloop play reported a failing step"
	exit 1
}

# The wall move (Down, puzzle 0 row 9 is wall) must leave the screen identical.
if ! cmp -s "$tmp/l1-enter.txt" "$tmp/l1-wall.txt"; then
	echo "m2: FAIL the Down move into a wall changed the screen"
	exit 1
fi
# The push move (Up, box above @) must change the board visibly.
if cmp -s "$tmp/l1-enter.txt" "$tmp/l1-push.txt"; then
	echo "m2: FAIL the Up move did not change the board"
	exit 1
fi
echo "m2: OK — list, Enter, board+status line, wall move no-op, push moves @ (moves 1 pushes 1), q quits"