#!/bin/sh
# M5: Board, moves, push — the board is drawn in place (alternate
# screen, no scroll) with the standard characters; the status line
# `Level N/100  moves M  pushes P` and the key legend are on screen;
# arrows move one square, walking into a box pushes it and counts a
# push, a move into a wall counts nothing; a resize redraws the board.
set -eu
cd "$(dirname "$0")/.."

BIN=$(mktemp -d)/qwenban
go build -o "$BIN" .

OPENLOOP=/home/openloop/.local/bin/openloop
[ -x "$OPENLOOP" ] || OPENLOOP=$(command -v openloop)

"$OPENLOOP" play --size 100x40 -- "$BIN" --level 1 <<'EOF'
wait Level 1/100  moves 0  pushes 0
expect arrows/WASD move  u undo  r restart  Esc list  q quit
expect ###    . #
expect #####@####
key Down
expect Level 1/100  moves 0  pushes 0
key Left
expect Level 1/100  moves 0  pushes 0
key Right
expect Level 1/100  moves 0  pushes 0
key Up
expect Level 1/100  moves 1  pushes 1
expect #####$$###
key q
ended
EOF
echo "m5: board + status + legend; Down/Left/Right into walls count nothing; Up pushes (moves 1 pushes 1)"

# Resize 100x40 -> 60x20 while level 1 is open: board and status line
# are redrawn in place (GOAL.md success 4).
S=qb-m5-$$
tmux new-session -d -s "$S" -x 100 -y 40 "$BIN --level 1"
sleep 1
tmux resize-window -t "$S" -x 60 -y 20
sleep 1
pane=$(tmux capture-pane -p -t "$S")
tmux kill-session -t "$S" 2>/dev/null || true
printf '%s\n' "$pane" | grep -q 'Level 1/100  moves 0  pushes 0' || {
	echo "m5: FAIL: status line gone after resize"
	exit 1
}
printf '%s\n' "$pane" | grep -q '#####@####' || {
	echo "m5: FAIL: board gone after resize"
	exit 1
}
echo "m5: resized 100x40 -> 60x20, board and status line redrawn in place"
echo "m5: OK"