#!/bin/sh
# M5: the board draws with the standard characters and a status line plus key
# line; a push counts moves and pushes; a blocked move counts nothing; a
# terminal resize redraws the board.
cd "$(dirname "$0")/.." || exit 1

OL=$(command -v openloop || echo /home/openloop/.local/bin/openloop)
go build -o qwenban . || { echo "m5: build failed"; exit 1; }

# The step list lives in a file written by a quoted heredoc: no shell
# continuation can truncate it, and the # lines inside are play's own comments
# (play skips them), never shell commands.
STEPS=$(mktemp) || exit 1
CAP=$(mktemp) || exit 1
SOCK="qwenban-m5-$$"
trap 'rm -f "$STEPS" "$CAP"; tmux -L "$SOCK" kill-server 2>/dev/null' EXIT

cat > "$STEPS" <<'EOF'
wait qwenban
key Enter
wait Level 1/100  moves 0  pushes 0
expect arrows/WASD move  u undo  r restart  Esc list  q quit
# untouched board: the standard chars, player boxed in on the last row
expect #####@####
expect ##### $###
expect ###    . #
# one up-move pushes the box at (7,5) onto the free (6,5)
key w
expect Level 1/100  moves 1  pushes 1
expect #####$$###
# left of the player is a wall: blocked, no move counted
key a
expect Level 1/100  moves 1  pushes 1
# a free floor move counts
key d
expect Level 1/100  moves 2  pushes 1
key q
ended 0
EOF

# Guard: every step must reach play. If the list were ever truncated (the old
# bug: comments broke the printf chain and 0 steps ran), the count drops and
# we fail instead of passing vacuously.
WANT=16
GOT=$(grep -cv '^[[:space:]]*\(#[[:space:]]*\|$\)' "$STEPS")
[ "$GOT" -eq "$WANT" ] || { echo "m5: step list truncated ($GOT of $WANT steps)"; exit 1; }

"$OL" play -- ./qwenban < "$STEPS" || { echo "m5: openloop play failed"; exit 1; }

# Resize redraw, on our own private tmux server: start wide, shrink to 30 cols.
# The 54-char key line fits on one line at 100 cols; after a real redraw at 30
# cols it wraps and "q quit" stays on screen, while a screen left unredrawn
# would be clipped at col 30 and lose it.
tmux -L "$SOCK" new-session -d -s m5 -x 100 -y 40 ./qwenban --level 1 || { echo "m5: tmux start failed"; exit 1; }
i=0
while [ $i -lt 50 ]; do
	tmux -L "$SOCK" capture-pane -t m5 -p | grep -q 'Level 1/100' && break
	i=$((i + 1))
	sleep 0.1
done
tmux -L "$SOCK" capture-pane -t m5 -p | grep -q 'arrows/WASD move  u undo  r restart  Esc list  q quit' || { echo "m5: key line not on one line before resize"; exit 1; }

tmux -L "$SOCK" resize-window -t m5 -x 30 -y 20 || { echo "m5: resize failed"; exit 1; }
i=0
while [ $i -lt 50 ]; do
	tmux -L "$SOCK" capture-pane -t m5 -p > "$CAP"
	grep -q 'q quit' "$CAP" && break
	i=$((i + 1))
	sleep 0.1
done
grep -q 'Level 1/100  moves 0  pushes 0' "$CAP" || { echo "m5: status line gone after resize"; exit 1; }
grep -q '#####@####' "$CAP" || { echo "m5: board not on screen after resize"; exit 1; }
grep -q 'q quit' "$CAP" || { echo "m5: key line not redrawn (wrapped) after resize"; exit 1; }
[ "$(tmux -L "$SOCK" list-panes -t m5 -F '#{pane_dead}')" = 0 ] || { echo "m5: qwenban died after resize"; exit 1; }

echo "m5: OK"