#!/bin/sh
# m4 — ACCEPTANCE.md M4: undo, restart, chaining.
# Drives the real TUI: solve level 1, u -> moves 31, r -> moves 0, solve
# again, Enter starts level 2.
set -eu
cd "$(dirname "$0")/.."
BIN=$(mktemp -d)/qwenban
go build -o "$BIN" .

SOLUTION='w d W W W W s d d w a w a a a d s s d s s s a W W W W a w d d d'

{
  echo "wait Level 1/100  moves 0"
  for k in $SOLUTION; do echo "key $k"; done
  echo "wait Solved in 32 moves, 17 pushes. Enter: next level"
  echo "key u"
  echo "wait Level 1/100  moves 31"
  echo "key r"
  echo "wait Level 1/100  moves 0  pushes 0"
  for k in $SOLUTION; do echo "key $k"; done
  echo "wait Solved in 32 moves, 17 pushes. Enter: next level"
  echo "key Enter"
  echo "wait Level 2/100  moves 0"
  echo "key q"
  echo "ended"
} | openloop play --size 100x40 -- "$BIN" --level 1
echo "m4: OK"
