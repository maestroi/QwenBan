#!/bin/sh
# m7 — ACCEPTANCE.md M7: terminal left as found.
# Quitting from the list or from a level leaves the screen byte-identical to
# the untouched screen (captured inside the pane before and after the game);
# a resize mid-game redraws the board and keys still count.
set -eu
cd "$(dirname "$0")/.."
BIN=$(mktemp -d)/qwenban
go build -o "$BIN" .
TMP=$(mktemp -d)

# The wrapper captures the pane before the game starts and after it quits;
# openloop play's own post-exit echo check would otherwise pollute the screen.
openloop play --size 100x40 -- sh -c "tmux capture-pane -p > $TMP/found1.txt; $BIN; tmux capture-pane -p > $TMP/after1.txt" <<EOF
sleep 1
key q
ended
EOF
cmp "$TMP/found1.txt" "$TMP/after1.txt" || {
  echo "m7: screen not restored after quitting the list" >&2; exit 1; }

openloop play --size 100x40 -- sh -c "tmux capture-pane -p > $TMP/found2.txt; $BIN --level 1; tmux capture-pane -p > $TMP/after2.txt" <<EOF
wait Level 1/100
key q
ended
EOF
cmp "$TMP/found2.txt" "$TMP/after2.txt" || {
  echo "m7: screen not restored after quitting a level" >&2; exit 1; }

S="qwenban-m7-$$"
trap 'tmux -L "$S" kill-server 2>/dev/null || true' EXIT
tmux -L "$S" -f /dev/null new-session -d -s g -x 100 -y 40 "$BIN --level 1"
sleep 1
tmux -L "$S" capture-pane -p -S -50 > "$TMP/before.txt"
grep -q '##########' "$TMP/before.txt" || {
  echo "m7: board not on screen before resize" >&2; exit 1; }
tmux -L "$S" resize-window -t g -x 60 -y 24
tmux -L "$S" send-keys -t g w
sleep 1
tmux -L "$S" capture-pane -p -S -50 > "$TMP/after.txt"
grep -q '##########' "$TMP/after.txt" || {
  echo "m7: board not redrawn after resize" >&2; exit 1; }
grep -q 'moves 1' "$TMP/after.txt" || {
  echo "m7: key not counted after resize" >&2; exit 1; }
echo "m7: OK"
