#!/bin/sh
# M3: Headless play. --headless --level N --moves ... prints the board and
# solved/not solved; U behaves like u; a blocked move does nothing; a bad
# letter is a one-line error + exit 1; puzzle 0's derived solution solves.
set -eu
cd "$(dirname "$0")/.."
export PATH="/usr/local/go/bin:$PATH"

go build -o qwenban .

# 'u' pushes the box at (5,7) onto (5,6): rows 7-9 (1-based) change.
out=$(./qwenban --headless --level 1 --moves u) || { echo "m3: u exited nonzero"; exit 1; }
last=$(printf '%s\n' "$out" | tail -1)
[ "$last" = "not solved" ] || { echo "m3: u last line: $last"; exit 1; }
[ "$(printf '%s\n' "$out" | sed -n '7p')" = '#####$$###' ] || { echo "m3: row 7: $(printf '%s\n' "$out" | sed -n '7p')"; exit 1; }
[ "$(printf '%s\n' "$out" | sed -n '8p')" = '#####@ ###' ] || { echo "m3: row 8: $(printf '%s\n' "$out" | sed -n '8p')"; exit 1; }
[ "$(printf '%s\n' "$out" | sed -n '9p')" = '##### ####' ] || { echo "m3: row 9: $(printf '%s\n' "$out" | sed -n '9p')"; exit 1; }

# 'U' gives the same board (the game works out pushes itself).
out2=$(./qwenban --headless --level 1 --moves U)
[ "$out" = "$out2" ] || { echo "m3: U differs from u"; exit 1; }

# 'd' walks into the wall: unchanged board, no move counted.
base=$(./qwenban --headless --level 1 --moves "")
blocked=$(./qwenban --headless --level 1 --moves d)
[ "$base" = "$blocked" ] || { echo "m3: blocked d changed the board"; exit 1; }

# A letter that is no move: one-line error, exit 1, never a panic.
err=$(./qwenban --headless --level 1 --moves lxl 2>&1) && rc=0 || rc=$?
[ "$rc" -eq 1 ] || { echo "m3: bad move exited $rc, want 1"; exit 1; }
[ "$(printf '%s\n' "$err" | wc -l)" -eq 1 ] || { echo "m3: bad move printed more than one line"; exit 1; }
case "$err" in *panic*) echo "m3: bad move panicked"; exit 1 ;; esac

# Puzzle 0's winning sequence (derived with a BFS solver): solved, exit 0.
solved=$(./qwenban --headless --level 1 --moves uuuudddruuuurdrulullldr) || { echo "m3: solution exited nonzero"; exit 1; }
[ "$(printf '%s\n' "$solved" | tail -1)" = "solved" ] || { echo "m3: solution last line: $(printf '%s\n' "$solved" | tail -1)"; exit 1; }
if printf '%s\n' "$solved" | grep -q '\$'; then
	echo "m3: solved board still has a loose box"; exit 1
fi

echo "m3: OK"
