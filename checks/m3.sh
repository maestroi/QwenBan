#!/bin/sh
# M3 (MVP): play one level.
# --level 1 draws the board in an alternate screen with the status line
# `Level 1/100  moves 0  pushes 0` and the key line; the solution keys
# reach `Solved in 23 moves, 15 pushes. Enter: next level`; u after the
# last push reverts board and counters; r restarts; both work after
# solving; pushing again brings the solved line back; Enter starts level
# 2; a resized terminal redraws the board. Driven with openloop play.
set -eu
cd "$(dirname "$0")/.."

BIN=$(mktemp -d)/qwenban
go build -o "$BIN" .

OPENLOOP=/home/openloop/.local/bin/openloop
[ -x "$OPENLOOP" ] || OPENLOOP=$(command -v openloop)

"$OPENLOOP" play --size 100x40 -- "$BIN" --level 1 <<'EOF'
wait Level 1/100  moves 0  pushes 0
expect arrows/WASD move  u undo  r restart  Esc list  q quit
expect #####@####
key Up Up Up Up Down Down Down Right Up Up Up Up Right Down Right Up Left Up Left Left Left Down Right
expect Solved in 23 moves, 15 pushes. Enter: next level
key u
expect Level 1/100  moves 22  pushes 14
absent Solved in
key r
expect Level 1/100  moves 0  pushes 0
key Up Up Up Up Down Down Down Right Up Up Up Up Right Down Right Up Left Up Left Left Left Down Right
expect Solved in 23 moves, 15 pushes. Enter: next level
key Enter
expect Level 2/100  moves 0  pushes 0
key q
ended
EOF
echo "m3: played level 1 to solved, undone, restarted, replayed, on to level 2"

# Resizing the terminal while playing redraws the board.
S=qb-m3-$$
tmux new-session -d -s "$S" -x 100 -y 40 "$BIN --level 1"
sleep 1
tmux resize-window -t "$S" -x 60 -y 20
sleep 1
pane=$(tmux capture-pane -p -t "$S")
tmux kill-session -t "$S" 2>/dev/null || true
printf '%s\n' "$pane" | grep -q 'Level 1/100  moves 0  pushes 0' || {
	echo "m3: FAIL: status line gone after resize"; exit 1; }
printf '%s\n' "$pane" | grep -q '#####@####' || {
	echo "m3: FAIL: board gone after resize"; exit 1; }
echo "m3: resized 100x40 -> 60x20, board and status line redrawn"
echo "m3: OK"