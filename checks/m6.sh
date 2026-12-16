#!/bin/sh
# M6: Terminal restored — the screen before launch and after quit are
# identical, q/Esc from a level or the list restore it, the shell still
# answers, and a resize while playing redraws the board. openloop play has
# no resize step, so this check drives tmux directly (private server,
# killed on exit).
set -eu
cd "$(dirname "$0")/.."
export PATH="/usr/local/go/bin:$PATH"

go build -o qwenban .

TMUX="tmux -L qwenban-m6"
$TMUX kill-server 2>/dev/null || true
trap '$TMUX kill-server 2>/dev/null || true' EXIT INT TERM

# A session whose screen is full of text and stays put: nothing new is
# printed after qwenban exits, so before/after screens must be identical.
$TMUX new-session -d -s m6 -x 80 -y 24 \
	"sh -c 'printf \"qwenban terminal check\\n\"; exec sleep 600'"
sleep 0.5
$TMUX capture-pane -t m6 -p > /tmp/qwenban-m6-before.txt

wait_for() { # TEXT
	i=0
	while [ "$i" -lt 50 ]; do
		if $TMUX capture-pane -t m6 -p | grep -q "$1"; then
			return 0
		fi
		i=$((i + 1))
		sleep 0.2
	done
	echo "m6: never saw: $1"
	$TMUX capture-pane -t m6 -p
	exit 1
}

# 1. Quit from the list with q: screen restored exactly.
$TMUX send-keys -t m6 './qwenban' Enter
wait_for 'levels 1-100'
$TMUX send-keys -t m6 'q'
wait_for 'qwenban terminal check'
$TMUX capture-pane -t m6 -p > /tmp/qwenban-m6-after1.txt
if ! cmp -s /tmp/qwenban-m6-before.txt /tmp/qwenban-m6-after1.txt; then
	echo "m6: screen after quitting the list differs:"
	diff /tmp/qwenban-m6-before.txt /tmp/qwenban-m6-after1.txt || true
	exit 1
fi

# 2. Esc from a level goes to the list; q from there restores too.
$TMUX send-keys -t m6 './qwenban --level 1' Enter
wait_for 'Level 1/100'
$TMUX send-keys -t m6 'Escape'
wait_for 'levels 1-100'
$TMUX send-keys -t m6 'q'
wait_for 'qwenban terminal check'
$TMUX capture-pane -t m6 -p > /tmp/qwenban-m6-after2.txt
if ! cmp -s /tmp/qwenban-m6-before.txt /tmp/qwenban-m6-after2.txt; then
	echo "m6: screen after quitting a level differs:"
	diff /tmp/qwenban-m6-before.txt /tmp/qwenban-m6-after2.txt || true
	exit 1
fi

# 3. Resize while playing redraws the board: at 13 rows the frame is
# re-anchored (row 1 blank, row 2 the first board row, status on row 13),
# not tmux-reflowed from the old 14-row frame.
$TMUX send-keys -t m6 './qwenban --level 1' Enter
wait_for 'Level 1/100'
$TMUX resize-window -t m6 -x 80 -y 13
wait_for 'Level 1/100'
row2=$($TMUX capture-pane -t m6 -p | sed -n '2p')
row13=$($TMUX capture-pane -t m6 -p | sed -n '13p')
case "$row2" in
'##########'*) ;;
*) echo "m6: after resize, row 2 is: [$row2]"; exit 1 ;;
esac
case "$row13" in
*'Level 1/100'*) ;;
*) echo "m6: after resize, status line missing: [$row13]"; exit 1 ;;
esac
$TMUX send-keys -t m6 'q'
wait_for 'qwenban terminal check'

# 4. The shell still answers after all that.
$TMUX send-keys -t m6 'echo M6-ALIVE' Enter
wait_for 'M6-ALIVE'

rm -f /tmp/qwenban-m6-before.txt /tmp/qwenban-m6-after1.txt /tmp/qwenban-m6-after2.txt
echo "m6: OK"
