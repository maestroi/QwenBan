#!/bin/sh
# M4: undo and restart, and the solved flow. u undoes the last move
# (board and counters), r restarts, a full solution shows the solved
# line, u keeps working after solving, the last push again re-solves,
# and Enter starts the next level.
set -e
cd "$(dirname "$0")/.."
go build -o qwenban .

# The 42 arrow keys that solve level 1 (Boxoban puzzle 0).
seq="Up Up Up Up Up Up Left Up Right Right Left Down Down Down Down Down Down Right Up Up Up Right Right Up Up Left Left Left Left Right Down Down Right Right Up Down Left Left Up Up Right Right"
[ "$(printf '%s\n' $seq | wc -w)" -eq 42 ] || { echo "m4: solution sequence is not 42 keys"; exit 1; }

tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
{
	cat <<'EOF'
wait 10s Level 1/100  moves 0  pushes 0
key Up
wait 10s Level 1/100  moves 1  pushes 1
type u
wait 10s Level 1/100  moves 0  pushes 0
expect #####$ ###
key Up
wait 10s Level 1/100  moves 1  pushes 1
type r
wait 10s Level 1/100  moves 0  pushes 0
expect #####@####
EOF
	for k in $seq; do echo "key $k"; done
	cat <<'EOF'
wait 10s Solved in 42 moves, 17 pushes. Enter: next level
type u
wait 10s Level 1/100  moves 41  pushes 16
key Right
wait 10s Solved in 42 moves, 17 pushes. Enter: next level
key Enter
wait 10s Level 2/100  moves 0  pushes 0
key q
ended 10s 0
EOF
} > "$tmp/script"
openloop play -- ./qwenban --level 1 < "$tmp/script"
echo "m4: ok"