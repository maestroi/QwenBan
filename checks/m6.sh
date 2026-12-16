#!/bin/sh
# M6 — Progress survives restart: with XDG_DATA_HOME pointed at a temp dir,
# solve built-in level 1 (the known 23-move solution) in the terminal and quit;
# start qwenban again with the same XDG_DATA_HOME: the list marks level 1
# "✓ best 23 moves" and the store file lives under $XDG_DATA_HOME/qwenban/.
set -e
cd "$(dirname "$0")/.."

go build -o qwenban .

d=$(mktemp -d)
trap 'rm -f qwenban; rm -rf "$d"' EXIT

# First session: solve level 1, quit. The list already shows the mark.
openloop play --size 100x40 --timeout 15s -- env XDG_DATA_HOME="$d" ./qwenban <<'EOF'
wait 10s Enter play
key Enter
expect Level 1/100  moves 0  pushes 0
type wwwwsssdwwwwdsdwawaaasd
expect Solved in 23 moves, 15 pushes. Enter: next level
key Escape
wait 10s Enter play
expect ✓ best 23 moves
key q
ended 0
type echo m6-first-ok
wait 10s m6-first-ok
EOF

# The store file exists under the temp XDG_DATA_HOME.
[ -f "$d/qwenban/builtin.json" ] || { echo "FAIL: no progress file under $d/qwenban"; exit 1; }

# Second session: fresh process, same store — the mark is still there.
openloop play --size 100x40 --timeout 15s -- env XDG_DATA_HOME="$d" ./qwenban <<'EOF'
wait 10s Enter play
expect ✓ best 23 moves
key q
ended 0
type echo m6-second-ok
wait 10s m6-second-ok
EOF

echo "m6: OK"