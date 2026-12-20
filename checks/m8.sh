#!/bin/sh
# M8: bare qwenban opens the level list 1-100; Down moves the selection,
# Enter starts it, Esc returns to the list, and q quits.
set -u
cd "$(dirname "$0")/.."
tmp=$(mktemp -d); trap 'rm -rf "$tmp"' EXIT INT TERM
go build -o "$tmp/qwenban" . || exit 1
PLAY=$(command -v openloop || echo /home/openloop/.local/bin/openloop)
"$PLAY" play --size 80x24 -- "$tmp/qwenban" <<'SCRIPT' || { echo "m8: openloop play failed"; exit 1; }
wait Select a level (1-100)
expect > Level 1
key Down
wait > Level 2
key Enter
wait Level 2/100  moves 0  pushes 0
key Escape
wait Select a level (1-100)
expect > Level 2
key q
ended 0
SCRIPT
echo "m8: OK"
