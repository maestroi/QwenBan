#!/bin/sh
# M2: headless plays levels without a TTY: final board with standard
# chars, last line solved/not solved, exit 0; blocked moves do nothing;
# a non-ludr letter gives a one-line error, exit 1.
cd "$(dirname "$0")/.." || exit 1

go build -o qwenban . || exit 1
status=0

# Bad move letter: one-line error, exit 1.
out=$(./qwenban --headless --level 1 --moves x 2>&1)
code=$?
[ $code -eq 1 ] || { echo "m2: bad move exited $code, want 1"; status=1; }
lines=$(printf '%s\n' "$out" | grep -c '')
[ "$lines" -le 1 ] || { echo "m2: bad move printed $lines lines"; status=1; }
printf '%s\n' "$out" | grep -qi panic && { echo "m2: bad move panicked"; status=1; }
printf 'bad move -> exit %d: %s\n' "$code" "$out"

# Any level, any moves: board rows then solved/not solved, exit 0.
out=$(./qwenban --headless --level 100 --moves l)
code=$?
[ $code -eq 0 ] || { echo "m2: level 100 exited $code, want 0"; status=1; }
last=$(printf '%s\n' "$out" | tail -1)
if [ "$last" != solved ] && [ "$last" != "not solved" ]; then
	echo "m2: last line $last, want solved/not solved"
	status=1
fi
rows=$(printf '%s\n' "$out" | grep -c '')
[ "$rows" -eq 11 ] || { echo "m2: printed $rows lines, want 11 (board + result)"; status=1; }
printf 'level 100 tail: %s (exit %d)\n' "$last" "$code"

# Blocked moves do nothing: level 1 starts with the player boxed in by
# walls on left/down/right, so "ldru" equals just the final push "u";
# if any of l/d/r had moved, the boards would differ.
blocked=$(./qwenban --headless --level 1 --moves ldru)
pushed=$(./qwenban --headless --level 1 --moves u)
base=$(./qwenban --headless --level 1 --moves "")
[ "$blocked" = "$pushed" ] || { echo "m2: blocked moves changed the board"; status=1; }
[ "$base" != "$pushed" ] || { echo "m2: push produced no change"; status=1; }
printf 'blocked-moves check done\n'

rm -f qwenban
exit $status