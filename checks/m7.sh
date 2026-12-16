#!/bin/sh
# m7: terminal stays respected — quitting from the list or from a level
# leaves the terminal as it was (screen restored, shell alive, no qwenban
# residue); resizing while playing redraws the board/list.
set -e
cd "$(dirname "$0")/.."
export PATH=/usr/local/go/bin:$PATH
OPENLOOP=${OPENLOOP:-$HOME/.local/bin/openloop}
tmp=$(mktemp -d)
sock=$tmp/tmux.sock
cleanup() {
	tmux -S "$sock" kill-server 2>/dev/null || true
	rm -rf "$tmp"
}
trap cleanup EXIT
go build -o "$tmp/qwenban" .

# Quit from the list: terminal restored (filler screen back, no residue),
# shell still answers (ended does that).
cat > "$tmp/quit-list" <<'EOF'
wait 30s qwenban
key q
ended
absent qwenban
absent 100/100
EOF
if ! "$OPENLOOP" play -- "$tmp/qwenban" < "$tmp/quit-list"; then
	echo "m7 FAIL: quit from list"
	exit 1
fi

# Quit from a level: same.
cat > "$tmp/quit-level" <<'EOF'
wait 30s qwenban
key Enter
wait 30s Level 1/100  moves 0  pushes 0
key q
ended
absent Level 1/100
absent qwenban
EOF
if ! "$OPENLOOP" play -- "$tmp/qwenban" < "$tmp/quit-level"; then
	echo "m7 FAIL: quit from level"
	exit 1
fi

# Resize while playing: the list viewport redraws to the new height, and
# the board stays intact when the level is resized mid-play.
tmux -S "$sock" new-session -d -s qb -x 80 -y 24 "$tmp/qwenban"
sleep 1
cap() { tmux -S "$sock" capture-pane -t qb -p; }
if ! cap | grep -q '22/100'; then
	echo "m7 FAIL: 80x24 list does not show the 22nd level"
	exit 1
fi
tmux -S "$sock" resize-window -t qb -x 80 -y 40
sleep 1
if ! cap | grep -q '38/100'; then
	echo "m7 FAIL: list did not redraw after resize to 80x40"
	exit 1
fi
tmux -S "$sock" send-keys -t qb Enter
sleep 1
if ! cap | grep -q 'Level 1/100  moves 0  pushes 0'; then
	echo "m7 FAIL: level 1 not started"
	exit 1
fi
tmux -S "$sock" resize-window -t qb -x 60 -y 20
sleep 1
board=$(cap)
case $board in
*"#####@####"*) ;;
*)
	echo "m7 FAIL: board not redrawn intact after resize mid-level"
	exit 1
	;;
esac
case $board in
*"Level 1/100  moves 0  pushes 0"*) ;;
*)
	echo "m7 FAIL: status line gone after resize mid-level"
	exit 1
	;;
esac
case $board in
*panic* | *goroutine*)
	echo "m7 FAIL: panic after resize"
	exit 1
	;;
esac
tmux -S "$sock" send-keys -t qb q
sleep 1
if tmux -S "$sock" has-session -t qb 2>/dev/null; then
	echo "m7 FAIL: q did not quit from the level"
	exit 1
fi
echo "m7 OK: quit from list/level restores the terminal; resize redraws"