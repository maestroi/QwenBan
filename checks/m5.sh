#!/bin/sh
# M5 — Playing a level: from the list, Enter opens level 1 (board top row
# "##########" per the reference puzzle 0, status "Level 1/100  moves 0  pushes 0");
# Up pushes the box above @ (moves 1, pushes 1); Down walks back (moves 2, pushes 1);
# Down into the wall is blocked (counters unchanged); q quits cleanly.
set -eu
cd "$(dirname "$0")/.."
TMP="$(mktemp -d)"; trap 'rm -rf "$TMP"' EXIT

go build -o "$TMP/qb" . || { echo "M5 FAIL: go build"; exit 1; }

cat > "$TMP/play.txt" <<'EOF'
wait 15s 100
key Enter
expect Level 1/100
expect moves 0
expect pushes 0
expect ##########
key Up
expect moves 1
expect pushes 1
key Down
expect moves 2
expect pushes 1
key Down
expect moves 2
absent moves 3
key q
ended 15s 0
EOF
/home/openloop/.local/bin/openloop play --size 100x40 -- "$TMP/qb" < "$TMP/play.txt" || {
	echo "M5 FAIL: openloop play steps failed"; exit 1; }
echo "M5 OK"
