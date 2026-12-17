#!/bin/sh
# M7: resize redraws, no panics — a terminal resized while playing
# redraws the board in place (alternate screen, no scroll); arbitrary
# keys never panic (the game exits cleanly). Driven with openloop play
# and a tmux window resize.
set -eu
cd "$(dirname "$0")/.."

BIN=$(mktemp -d)/qwenban
go build -o "$BIN" .

OPENLOOP=/home/openloop/.local/bin/openloop
[ -x "$OPENLOOP" ] || OPENLOOP=$(command -v openloop)

# Resize 100x40 -> 60x20 while level 1 is open: board and status line
# are still drawn whole.
S=qb-m7-$$
tmux new-session -d -s "$S" -x 100 -y 40 "$BIN --level 1"
sleep 1
tmux resize-window -t "$S" -x 60 -y 20
sleep 1
pane=$(tmux capture-pane -p -t "$S")
tmux kill-session -t "$S" 2>/dev/null || true
printf '%s\n' "$pane" | grep -q 'Level 1/100  moves 0  pushes 0' || {
	echo "m7: FAIL: status line gone after resize"
	exit 1
}
printf '%s\n' "$pane" | grep -q '#####@####' || {
	echo "m7: FAIL: board gone after resize"
	exit 1
}
echo "m7: resized 100x40 -> 60x20, board and status line redrawn"

# Key mash: letters, symbols, function keys, arrows — the game must
# never panic and must exit cleanly on q.
"$OPENLOOP" play --size 100x40 -- "$BIN" --level 1 <<'EOF'
wait Level 1/100  moves 0  pushes 0
type aqwsdxz1!@#
key Up Down Left Right Enter Space Tab F1 F2
type HURD
key u r
key Escape
key q
ended
EOF
echo "m7: key mash (letters, symbols, F-keys, arrows, Esc) — no panic, clean exit"
echo "m7: OK"