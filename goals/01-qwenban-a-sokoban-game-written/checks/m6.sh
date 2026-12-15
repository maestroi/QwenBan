#!/bin/sh
# M6 — Undo and restart: u undoes the last move (a pushed box comes back — the screen
# returns to the start-of-level screen), repeatable; r resets the level; both still
# work after the solved line appears. Needs the level-1 solution recorded below
# (lowercase l u r d letters; derived when M6/M7 land); empty = fail.
set -eu
cd "$(dirname "$0")/.."
# WASD letters (w up, a left, s down, d right): the lurld twin
# "uuuudddruuuurdrulullldr" (23 moves, 15 pushes, BFS over the pinned puzzle 0
# rows, headless-confirmed) typed as WASD because in the TUI u/r are
# undo/restart and d is right, so lurld cannot be typed here.
SOLUTION="wwwwsssdwwwwdsdwawaaasd"
TMP="$(mktemp -d)"; trap 'rm -rf "$TMP"' EXIT

[ -n "$SOLUTION" ] || { echo "M6 FAIL: level-1 solution not recorded yet"; exit 1; }
go build -o "$TMP/qb" . || { echo "M6 FAIL: go build"; exit 1; }

cat > "$TMP/play.txt" <<EOF
wait 15s 100
key Enter
expect Level 1/100
screen $TMP/start.txt
key Up
expect pushes 1
key u
expect moves 0
expect pushes 0
screen $TMP/afteru.txt
key r
expect Level 1/100
type $SOLUTION
expect Solved in
key u
absent Solved in
key r
expect Level 1/100
key q
ended 15s 0
EOF
/home/openloop/.local/bin/openloop play --size 100x40 -- "$TMP/qb" < "$TMP/play.txt" || {
	echo "M6 FAIL: openloop play steps failed"; exit 1; }
if ! cmp -s "$TMP/start.txt" "$TMP/afteru.txt"; then
	echo "M6 FAIL: board after u does not match the start-of-level screen"
	/home/openloop/.local/bin/openloop firstdiff "$TMP/afteru.txt" "$TMP/start.txt" 3 || true
	exit 1
fi
echo "M6 OK"
