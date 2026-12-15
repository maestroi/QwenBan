#!/bin/sh
# IDLE — after opening a level the event loop keeps applying move keys after
# idle. The QA "move keys dead after any pause" report (runs 26-30) was a
# misdiagnosis: every "dead" press was Right/d, and Right from level 1's start
# is a wall-blocked move — game.go Move leaves board and counters untouched for
# blocked moves (pinned v0.1.0 behavior), with or without a pause. This check
# drives the legal moves with a 1s pause before each and compares exact counter
# values: Up pushes (moves 1, headless --moves u changes the board), Right
# walks (moves 2, headless --moves ur), q quits with 0.
set -eu
cd "$(dirname "$0")/.."
TMP="$(mktemp -d)"; trap 'rm -rf "$TMP"' EXIT

go build -o "$TMP/qb" . || { echo "IDLE FAIL: go build"; exit 1; }

cat > "$TMP/play.txt" <<'EOF'
wait 15s Levels 1-100
key Enter
wait 15s Level 1/100  moves 0
sleep 1
key Up
wait 10s Level 1/100  moves 1
sleep 1
key Right
wait 10s Level 1/100  moves 2
sleep 1
key q
ended 15s 0
EOF
/home/openloop/.local/bin/openloop play --size 100x40 -- "$TMP/qb" < "$TMP/play.txt" || {
	echo "IDLE FAIL: move keys not applied after idle (moves 1 / moves 2 not reached)"; exit 1; }

echo "IDLE OK"
