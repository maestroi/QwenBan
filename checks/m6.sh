#!/bin/sh
# M6: flags and resize: --level N starts that level directly (board of
# puzzle N-1, status Level N/100  moves 0  pushes 0, no list step);
# resizing redraws in place; quitting leaves the terminal as found (a
# marker printed before the game is still on screen) and the shell
# still answers.
cd "$(dirname "$0")/.." || exit 1

go build -o qwenban . || exit 1
sock="qwenban-m6-$$"
status=0

tmux -L "$sock" new-session -d -s q -x 80 -y 24 || exit 1
tmux -L "$sock" send-keys -t q 'echo MARKER-FOUND' Enter
sleep 0.5
tmux -L "$sock" send-keys -t q './qwenban --level 5' Enter
sleep 1

pane=$(tmux -L "$sock" capture-pane -p -t q)
printf '%s\n' "$pane" | grep -qF 'Level 5/100  moves 0  pushes 0' ||
	{ echo "m6: level 5 status line missing"; status=1; }
printf '%s\n' "$pane" | grep -qF '## .  $  #' ||
	{ echo "m6: level 5 board (puzzle 4) missing"; status=1; }
printf '%s\n' "$pane" | grep -qF 'levels 1-100' &&
	{ echo "m6: list screen shown despite --level 5"; status=1; }

tmux -L "$sock" resize-window -t q -x 100 -y 40
sleep 0.7
pane2=$(tmux -L "$sock" capture-pane -p -t q)
printf '%s\n' "$pane2" | grep -qF '## .  $  #' ||
	{ echo "m6: board not redrawn after resize"; status=1; }

tmux -L "$sock" send-keys -t q q
sleep 0.7
pane3=$(tmux -L "$sock" capture-pane -p -t q)
printf '%s\n' "$pane3" | grep -qF 'MARKER-FOUND' ||
	{ echo "m6: terminal not restored after quitting"; status=1; }

tmux -L "$sock" send-keys -t q 'echo ALIVE-CHECK' Enter
sleep 0.5
tmux -L "$sock" capture-pane -p -t q | grep -qF 'ALIVE-CHECK' ||
	{ echo "m6: shell not answering after the game"; status=1; }

tmux -L "$sock" kill-server
rm -f qwenban
exit $status