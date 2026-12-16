#!/bin/sh
# m3 — ACCEPTANCE.md M3: play level one (MVP).
# Drives the real TUI: the verified 32-move solution typed key-by-key ends
# with the solved line and all four boxes on goals.
set -eu
cd "$(dirname "$0")/.."
BIN=$(mktemp -d)/qwenban
go build -o "$BIN" .
TMP=$(mktemp -d)

# Verified level-1 solution, WASD form (upper case = push).
SOLUTION='w d W W W W s d d w a w a a a d s s d s s s a W W W W a w d d d'

{
  echo "wait Level 1/100  moves 0"
  for k in $SOLUTION; do echo "key $k"; done
  echo "wait Solved in 32 moves, 17 pushes. Enter: next level"
  echo "screen $TMP/solved.txt"
  echo "key q"
  echo "ended"
} | openloop play --size 100x40 -- "$BIN" --level 1

boxes=$(grep -o '\*' "$TMP/solved.txt" | wc -l)
[ "$boxes" -eq 4 ] || { echo "m3: $boxes boxes on goals, want 4" >&2; exit 1; }
grep -q '\$' "$TMP/solved.txt" && {
  echo "m3: a box is still loose on the board" >&2; exit 1; }
echo "m3: OK"
