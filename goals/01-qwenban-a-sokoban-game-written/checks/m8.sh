#!/bin/sh
# M8 — Direct start and resize: ./qwenban --level 42 opens level 42 immediately
# (status "Level 42/100  moves 0", q quits cleanly); resizing the terminal redraws
# the board in place — driven with tmux resize-window (openloop play cannot resize),
# asserting the window really resized and the board is still drawn after it.
set -eu
cd "$(dirname "$0")/.."
TMP="$(mktemp -d)"; trap 'rm -rf "$TMP"' EXIT

go build -o "$TMP/qb" . || { echo "M8 FAIL: go build"; exit 1; }

cat > "$TMP/play.txt" <<'EOF'
wait 15s Level 42/100
expect moves 0
key q
ended 15s 0
EOF
/home/openloop/.local/bin/openloop play --size 100x40 -- "$TMP/qb" --level 42 < "$TMP/play.txt" || {
	echo "M8 FAIL: direct start via openloop play failed"; exit 1; }

# Resize: run in tmux, capture, resize, capture again.
SOCK="$TMP/tmux"
trap 'tmux -S "$SOCK" kill-server 2>/dev/null || true; rm -rf "$TMP"' EXIT
tmux -S "$SOCK" -f /dev/null new-session -d -s main -x 100 -y 40 "$TMP/qb --level 42"
sleep 1
tmux -S "$SOCK" capture-pane -p -t main > "$TMP/a.txt"
grep -q 'Level 42/100' "$TMP/a.txt" || { echo "M8 FAIL: --level 42 not shown before resize"; exit 1; }
before=$(tmux -S "$SOCK" display-message -p -t main '#{window_width}x#{window_height}')
tmux -S "$SOCK" resize-window -t main -x 120 -y 50
sleep 1
after=$(tmux -S "$SOCK" display-message -p -t main '#{window_width}x#{window_height}')
tmux -S "$SOCK" capture-pane -p -t main > "$TMP/b.txt"
[ "$before" = "100x40" ] && [ "$after" = "120x50" ] || { echo "M8 FAIL: tmux resize did not apply ($before -> $after)"; exit 1; }
grep -q 'Level 42/100' "$TMP/b.txt" || { echo "M8 FAIL: board gone after resize (no redraw in place)"; exit 1; }
if cmp -s "$TMP/a.txt" "$TMP/b.txt"; then
	echo "M8 FAIL: screen identical after resize — board not redrawn"
	exit 1
fi
tmux -S "$SOCK" kill-server 2>/dev/null || true
echo "M8 OK"
