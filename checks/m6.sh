#!/bin/sh
# M6: Terminal restored — quitting from the list or from a level leaves the
# terminal as it was: the shell's prior screen intact, no trace of the game
# frame, the shell still answers (openloop play's ended proves that), and a
# resize while playing redraws the board. openloop play has no resize step,
# so this check drives tmux directly (private server, killed on exit).
set -eu
cd "$(dirname "$0")/.."
export PATH="/usr/local/go/bin:$PATH:/home/openloop/.local/bin"

go build -o qwenban .

TMUX="tmux -L qwenban-m6"
$TMUX kill-server 2>/dev/null || true
trap '$TMUX kill-server 2>/dev/null || true' EXIT INT TERM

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

wait_gone() { # TEXT
	i=0
	while [ "$i" -lt 50 ]; do
		if ! $TMUX capture-pane -t m6 -p | grep -q "$1"; then
			return 0
		fi
		i=$((i + 1))
		sleep 0.2
	done
	echo "m6: still on screen: $1"
	$TMUX capture-pane -t m6 -p
	exit 1
}

# 1. Quit from the list with q: the prior screen stays, no game frame left.
$TMUX new-session -d -s m6 -x 80 -y 24 'exec sh'
sleep 0.3
$TMUX send-keys -t m6 'echo M6-PREFILL' Enter
wait_for 'M6-PREFILL'
$TMUX capture-pane -t m6 -p > /tmp/qwenban-m6-before.txt
$TMUX send-keys -t m6 './qwenban' Enter
wait_for 'levels 1-100'
$TMUX send-keys -t m6 'q'
wait_gone 'levels 1-100'
wait_for 'M6-PREFILL'
$TMUX capture-pane -t m6 -p > /tmp/qwenban-m6-after1.txt
grep -q 'M6-PREFILL' /tmp/qwenban-m6-after1.txt ||
	{ echo "m6: prior screen gone after quitting the list"; cat /tmp/qwenban-m6-after1.txt; exit 1; }
if grep -q 'arrows/WASD' /tmp/qwenban-m6-after1.txt; then
	echo "m6: game frame left on screen after quitting the list"
	exit 1
fi
# the pre-launch lines are still the top of the screen
head -2 /tmp/qwenban-m6-before.txt > /tmp/qwenban-m6-b2.txt
head -2 /tmp/qwenban-m6-after1.txt > /tmp/qwenban-m6-a2.txt
cmp -s /tmp/qwenban-m6-b2.txt /tmp/qwenban-m6-a2.txt ||
	{ echo "m6: top of screen changed after quitting the list"; diff /tmp/qwenban-m6-b2.txt /tmp/qwenban-m6-a2.txt; exit 1; }

# 2. Esc from a level goes to the list; q from there restores too.
$TMUX send-keys -t m6 './qwenban --level 1' Enter
wait_for 'Level 1/100'
$TMUX send-keys -t m6 'Escape'
wait_for 'levels 1-100'
$TMUX send-keys -t m6 'q'
wait_gone 'levels 1-100'
wait_for 'M6-PREFILL'
$TMUX capture-pane -t m6 -p > /tmp/qwenban-m6-after2.txt
grep -q 'M6-PREFILL' /tmp/qwenban-m6-after2.txt ||
	{ echo "m6: prior screen gone after quitting a level"; exit 1; }
if grep -q 'Level 1/100' /tmp/qwenban-m6-after2.txt; then
	echo "m6: game frame left on screen after quitting a level"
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
wait_gone 'Level 1/100'

rm -f /tmp/qwenban-m6-before.txt /tmp/qwenban-m6-after1.txt /tmp/qwenban-m6-after2.txt \
	/tmp/qwenban-m6-b2.txt /tmp/qwenban-m6-a2.txt

# 4. openloop play: quitting from the list and from a level both return to
# a shell that still answers (ended runs the shell's echo).
openloop play --timeout 20s -- ./qwenban <<'EOF'
wait qwenban - Sokoban: levels 1-100
key q
ended 0
EOF
openloop play --timeout 20s -- ./qwenban --level 1 <<'EOF'
wait Level 1/100  moves 0  pushes 0
key Escape
wait qwenban - Sokoban: levels 1-100
key q
ended 0
EOF

echo "m6: OK"
