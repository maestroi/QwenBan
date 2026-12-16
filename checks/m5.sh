#!/bin/sh
# M5: Undo, restart, solved. Play level 1 from the list with arrow keys to
# solved (puzzle 0's derived solution, 23 moves, 15 pushes); u undoes the
# last push (22/14), pushing again re-solves (23/15) and the counters match
# the moves made; r restarts, and both keep working after solving.
set -eu
cd "$(dirname "$0")/.."
export PATH="/usr/local/go/bin:$PATH:/home/openloop/.local/bin"

go build -o qwenban .

openloop play --timeout 30s -- ./qwenban <<'EOF'
wait qwenban - Sokoban: levels 1-100
key Enter
wait Level 1/100  moves 0  pushes 0
key Up
key Up
key Up
key Up
key Down
key Down
key Down
key Right
key Up
key Up
key Up
key Up
key Right
key Down
key Right
key Up
key Left
key Up
key Left
key Left
key Left
key Down
key Right
wait Solved in 23 moves, 15 pushes. Enter: next level
key u
wait Level 1/100  moves 22  pushes 14
key Right
wait Solved in 23 moves, 15 pushes. Enter: next level
key r
wait Level 1/100  moves 0  pushes 0
key q
ended 0
EOF

# Enter after solving starts the next level.
openloop play --timeout 30s -- ./qwenban --level 1 <<'EOF'
wait Level 1/100  moves 0  pushes 0
key Up
key Up
key Up
key Up
key Down
key Down
key Down
key Right
key Up
key Up
key Up
key Up
key Right
key Down
key Right
key Up
key Left
key Up
key Left
key Left
key Left
key Down
key Right
wait Solved in 23 moves, 15 pushes. Enter: next level
key Enter
wait Level 2/100  moves 0  pushes 0
key q
ended 0
EOF

# After level 100, Enter returns to the list (puzzle 99's derived
# solution: 22 moves, 9 pushes).
openloop play --timeout 30s -- ./qwenban --level 100 <<'EOF'
wait Level 100/100  moves 0  pushes 0
key Right
key Up
key Right
key Right
key Down
key Right
key Down
key Left
key Down
key Down
key Up
key Up
key Left
key Up
key Left
key Down
key Down
key Left
key Down
key Left
key Down
key Right
wait Solved in 22 moves, 9 pushes. Enter: next level
key Enter
wait qwenban - Sokoban: levels 1-100
key q
ended 0
EOF

echo "m5: OK"
