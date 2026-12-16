#!/bin/sh
# m6.sh — ACCEPTANCE.md M6: clean errors and terminal restore.
# Bad input gives one error line and exit 1; q/Esc from list or level leaves
# the terminal usable again (openloop play's `ended` step: the command exits
# and the shell still answers); a resize during play redraws the board —
# judged by shrinking the pane under the running game and reading the pane
# back: the hint line must appear at the new bottom edge (viewport 36 -> 16),
# which only happens on a SIGWINCH redraw.
set -e
here=$(cd "$(dirname "$0")/.." && pwd)
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"; tmux -L m6check kill-server 2>/dev/null || true' EXIT
cd "$here"
go build -o "$tmp/qwenban" .
openloop=$(command -v openloop || echo /home/openloop/.local/bin/openloop)
fails=0

# One-line errors, exit 1.
for args in "--level 101" "--level 0" "--level abc" "--bogus"; do
	rc=0
	out=$("$tmp/qwenban" $args 2>&1) || rc=$?
	lines=$(printf '%s\n' "$out" | grep -c '' || true)
	if [ "$rc" -ne 1 ] || [ "$lines" -ne 1 ]; then
		echo "m6: FAIL 'qwenban $args': exit $rc, $lines line(s), want exit 1 and one line"
		fails=$((fails + 1))
	fi
done

# q from list, Esc from a level back to the list, q from a level: terminal
# left as it was — play's `ended` checks the exit code and that the shell
# answers afterwards.
for steps in "key q" "key Enter
expect Level 1/100  moves 0  pushes 0
key Escape
expect qwenban - Sokoban, Boxoban levels 1-100
key q" "key Enter
expect Level 1/100  moves 0  pushes 0
key q"; do
	printf 'wait qwenban\n%s\nended 0\n' "$steps" > "$tmp/play.script"
	if ! "$openloop" play --size 100x40 --pace 60ms -- "$tmp/qwenban" < "$tmp/play.script" > "$tmp/play.out" 2>&1; then
		echo "m6: FAIL terminal-restore play run failed:"
		tail -3 "$tmp/play.out" | sed 's/^/m6:   /'
		fails=$((fails + 1))
	fi
done

# Resize during play redraws: run the list in a 100x40 pane, shrink to 60x20,
# read the pane back — the hint line sits at the new bottom only after a redraw.
tmux -L m6check kill-server 2>/dev/null || true
tmux -L m6check new-session -d -s m6 -x 100 -y 40 "$tmp/qwenban"
sleep 1
tmux -L m6check capture-pane -p -t m6 > "$tmp/big.txt"
grep -q "qwenban - Sokoban" "$tmp/big.txt" || { echo "m6: FAIL list not drawn in 100x40 pane"; fails=$((fails + 1)); }
tmux -L m6check resize-window -t m6 -x 60 -y 20
sleep 1
tmux -L m6check capture-pane -p -t m6 > "$tmp/small.txt"
if ! grep -q "up/down or w/s select" "$tmp/small.txt"; then
	echo "m6: FAIL no redraw after resize to 60x20 (hint line not at the new bottom)"
	fails=$((fails + 1))
fi
# Mid-level resize: open a level, resize, board and status line still drawn.
tmux -L m6check send-keys -t m6 Enter
sleep 1
tmux -L m6check resize-window -t m6 -x 80 -y 30
sleep 1
tmux -L m6check capture-pane -p -t m6 > "$tmp/mid.txt"
if ! grep -q "Level 1/100  moves 0  pushes 0" "$tmp/mid.txt"; then
	echo "m6: FAIL board not redrawn after mid-level resize"
	fails=$((fails + 1))
fi
tmux -L m6check kill-server 2>/dev/null || true

[ "$fails" -eq 0 ] || { echo "m6: FAIL $fails check(s) failed"; exit 1; }
echo "m6: OK — one-line errors exit 1; q/Esc leave the terminal answering; resize redraws (list and mid-level)"