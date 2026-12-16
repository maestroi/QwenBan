#!/bin/sh
# M6: the terminal stays healthy. A resize while playing redraws the
# board whole; after q from a level, the pre-run screen text is back on
# screen (alternate screen left) and the game exited cleanly. openloop
# play cannot resize mid-run, so this drives tmux directly.
set -e
cd "$(dirname "$0")/.."
go build -o qwenban .
root=$(pwd)

tmp=$(mktemp -d)
srv="qwenban-m6-$$"
cleanup() {
	tmux -L "$srv" kill-server 2>/dev/null || true
	rm -rf "$tmp"
}
trap cleanup EXIT

cat > "$tmp/fill.sh" <<EOF
#!/bin/sh
cd "$root"
i=1
while [ \$i -le 30 ]; do echo "filler \$i"; i=\$((i + 1)); done
./qwenban --level 1
echo "game exited rc=\$?"
EOF

tmux -L "$srv" new-session -d -x 80 -y 24 -s game "sh $tmp/fill.sh; sleep 300"

wait_for() {
	i=0
	while [ $i -lt 100 ]; do
		if tmux -L "$srv" capture-pane -p -t game | grep -qF "$1"; then
			return 0
		fi
		i=$((i + 1))
		sleep 0.1
	done
	echo "m6: timeout waiting for: $1"
	return 1
}

# The level is up and playable.
wait_for "Level 1/100  moves 0  pushes 0"

# Resize mid-level: the board must be redrawn whole.
tmux -L "$srv" resize-window -t game -x 100 -y 40
i=0
while [ $i -lt 50 ]; do
	cap=$(tmux -L "$srv" capture-pane -p -t game)
	printf '%s\n' "$cap" | grep -qF "#####@####" && break
	i=$((i + 1))
	sleep 0.1
done
printf '%s\n' "$cap" | grep -qF "#####@####" || { echo "m6: board not redrawn after resize"; printf '%s\n' "$cap"; exit 1; }
printf '%s\n' "$cap" | grep -qF "Level 1/100  moves 0  pushes 0" || { echo "m6: status line gone after resize"; exit 1; }
printf '%s\n' "$cap" | grep -qF "arrows/WASD move  u undo  r restart  Esc list  q quit" || { echo "m6: hint line gone after resize"; exit 1; }

# Quit: the pre-run screen text is back and the game exited cleanly.
tmux -L "$srv" send-keys -t game q
wait_for "game exited rc=0"
cap=$(tmux -L "$srv" capture-pane -p -t game)
printf '%s\n' "$cap" | grep -qF "filler" || { echo "m6: pre-run screen not restored"; printf '%s\n' "$cap"; exit 1; }

echo "m6: ok"