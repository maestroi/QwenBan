#!/bin/sh
# m2 — ACCEPTANCE.md M2: browse the level list.
# Drives the real TUI with openloop play: levels 1-100 shown (no phantom row),
# Down moves the selection marker, Enter starts, q quits cleanly.
set -eu
cd "$(dirname "$0")/.."
BIN=$(mktemp -d)/qwenban
go build -o "$BIN" .
TMP=$(mktemp -d)

openloop play --size 100x40 -- "$BIN" <<EOF
wait qwenban - Sokoban
key Down
key Down
key Down
screen $TMP/list.txt
key Enter
wait Level 4/100
key q
ended
EOF

grep -Eq '^> *4 *$' "$TMP/list.txt" || {
  echo "m2: selection marker not on level 4 after 3 downs" >&2; exit 1; }
grep -Eq '^[[:space:]]*>?[[:space:]]*0[[:space:]]*$' "$TMP/list.txt" && {
  echo "m2: phantom level 0 shown in the list" >&2; exit 1; }
echo "m2: OK"
