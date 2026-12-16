#!/bin/sh
# m3.sh — ACCEPTANCE.md M3: pushes undo restart solve.
# Solved level 1 by hand with arrow keys (the BFS solution of Boxoban puzzle 0,
# UUUUdddrUUUURdrUlULLLdR = 23 moves, 15 pushes), checks the solved line and
# counters, undoes the last push with u, re-pushes to solved, restarts with r,
# solves again and Enter moves to level 2 — all driven with `openloop play`.
set -e
here=$(cd "$(dirname "$0")/.." && pwd)
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
cd "$here"
go build -o "$tmp/qwenban" .
openloop=$(command -v openloop || echo /home/openloop/.local/bin/openloop)

SOLUTION="key Up Up Up Up Down Down Down Right Up Up Up Up Right Down Right Up Left Up Left Left Left Down Right"

cat > "$tmp/play.script" <<EOF
wait qwenban
expect >   1
key Enter
expect Level 1/100  moves 0  pushes 0
$SOLUTION
expect Solved in 23 moves, 15 pushes. Enter: next level
type u
expect Level 1/100  moves 22  pushes 14
absent Solved in 23 moves, 15 pushes
key Right
expect Solved in 23 moves, 15 pushes. Enter: next level
type r
expect Level 1/100  moves 0  pushes 0
$SOLUTION
expect Solved in 23 moves, 15 pushes. Enter: next level
key Enter
expect Level 2/100  moves 0  pushes 0
key q
ended 0
EOF

"$openloop" play --size 100x40 --pace 40ms -- "$tmp/qwenban" < "$tmp/play.script" || {
	echo "m3: FAIL openloop play reported a failing step"
	exit 1
}
echo "m3: OK — solved line 'Solved in 23 moves, 15 pushes', u rolls back the push, r restarts, both after solving, Enter goes to level 2"