#!/bin/sh
# M3 (0.2.0): hint key leads play — in built-in level 1, h marks the box
# to push next (reverse video) and the status line names the push; the
# hint's solution replayed push by push ends solved; after a wrong push
# h still leads if a solution exists; a box pushed to a dead position
# (goal-less bottom row, dead corner) says "no solution from here".
# openloop play has no escape-code capture, so the mark is checked with
# tmux directly (private server, killed on exit).
set -eu
cd "$(dirname "$0")/.."
export PATH="/usr/local/go/bin:$PATH:/home/openloop/.local/bin"

go build -o qwenban .
xdg=$(mktemp -d)
script=$(mktemp)

# keys_for SOLUTION: one openloop play key line per solution letter.
keys_for() {
	i=0
	while [ "$i" -lt "${#1}" ]; do
		c=$(printf '%s' "$1" | cut -c$((i + 1)) | tr 'A-Z' 'a-z')
		case "$c" in
		l) echo "key Left" ;;
		u) echo "key Up" ;;
		r) echo "key Right" ;;
		d) echo "key Down" ;;
		*) echo "g2-m3: bad letter $c"; exit 1 ;;
		esac
		i=$((i + 1))
	done
}

# 1. tmux: h marks the box and names the push; the mark is reverse video.
TMUX="tmux -L qwenban-g2m3"
$TMUX kill-server 2>/dev/null || true
trap '$TMUX kill-server 2>/dev/null || true' EXIT INT TERM

wait_for() { # TEXT
	i=0
	while [ "$i" -lt 50 ]; do
		if $TMUX capture-pane -t g2m3 -p | grep -q "$1"; then
			return 0
		fi
		i=$((i + 1))
		sleep 0.2
	done
	echo "g2-m3: never saw: $1"
	$TMUX capture-pane -t g2m3 -p
	exit 1
}

$TMUX new-session -d -s g2m3 -x 80 -y 24 'exec sh'
sleep 0.3
$TMUX send-keys -t g2m3 './qwenban --level 1' Enter
wait_for 'Level 1/100'
$TMUX send-keys -t g2m3 'h'
wait_for 'hint: push the box at row 8, column 6 up'
# the marked box is drawn in reverse video (ESC[7m ... ESC[0m)
rev=$(printf '\033[7m')
if ! $TMUX capture-pane -t g2m3 -p -e | grep -qF "$rev"; then
	echo "g2-m3: no reverse-video mark on the board"
	$TMUX capture-pane -t g2m3 -p -e
	exit 1
fi
# any move clears the hint (Up pushes the box at (5,7): moves 1, pushes 1)
$TMUX send-keys -t g2m3 'Up'
wait_for 'Level 1/100  moves 1  pushes 1'
if $TMUX capture-pane -t g2m3 -p | grep -q 'hint:'; then
	echo "g2-m3: hint survived a move"
	exit 1
fi
$TMUX send-keys -t g2m3 'q'

# 2. openloop play: the hint's solution followed to solved (level 1).
sol=$(./qwenban solve testdata/unfiltered-01.xsb)
script=$(mktemp)
{
	echo "wait Level 1/100  moves 0  pushes 0"
	echo "key h"
	echo "wait hint: push the box at row 8, column 6 up"
	keys_for "$sol"
	echo "wait Solved in"
	echo "key q"
	echo "ended 0"
} >"$script"
openloop play --timeout 60s -- ./qwenban --level 1 <"$script" ||
	{ echo "g2-m3: following the hint did not solve level 1"; exit 1; }

# 3. A wrong push leaves a solvable position: h still leads. deadlock.xsb:
# right, right, down pushes the box to row 3 (alive); h hints; one more
# down strands it on the goal-less bottom row; h says stuck.
{
	echo "wait qwenban - Sokoban: deadlock.xsb levels 1-1"
	echo "key Enter"
	echo "wait Level 1/1  moves 0  pushes 0"
	echo "key Right"
	echo "key Right"
	echo "key Down"
	echo "key h"
	echo "wait hint: push the box at row"
	echo "key Down"
	echo "key h"
	echo "wait no solution from here: u undo, r restart"
	echo "key u"
	echo "wait Level 1/1  moves 3  pushes 1"
	echo "absent no solution from here"
	echo "key q"
	echo "ended 0"
} >"$script"
openloop play --timeout 30s -- env XDG_DATA_HOME="$xdg" \
	./qwenban play testdata/deadlock.xsb <"$script" ||
	{ echo "g2-m3: wrong-push/stuck flow failed"; exit 1; }

# 4. A dead corner: corner.xsb, the box walked into the top-left corner.
{
	echo "wait qwenban - Sokoban: corner.xsb levels 1-1"
	echo "key Enter"
	echo "wait Level 1/1  moves 0  pushes 0"
	echo "key Right"
	echo "key Right"
	echo "key Right"
	echo "key Down"
	echo "key Left"
	echo "key Left"
	echo "key Down"
	echo "key Left"
	echo "key Up"
	echo "key h"
	echo "wait no solution from here: u undo, r restart"
	echo "key q"
	echo "ended 0"
} >"$script"
openloop play --timeout 30s -- env XDG_DATA_HOME="$xdg" \
	./qwenban play testdata/corner.xsb <"$script" ||
	{ echo "g2-m3: dead corner flow failed"; exit 1; }
rm -rf "$xdg" "$script"

echo "g2-m3: OK"