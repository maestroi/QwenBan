#!/bin/sh
# M2: headless level play.
# --headless --level N --moves <letters> prints the level's rows with the
# standard characters and ends with solved/not solved, exit 0; a letter
# that is not a move gives one line of error, exit 1; a blocked move does
# nothing. Level 1's rows must equal puzzle ; 0 of the pinned Boxoban
# file. Judged by running the binary.
set -eu
cd "$(dirname "$0")/.."

BIN=$(mktemp -d)/qwenban
go build -o "$BIN" .
echo "m2: go build ok"

URL=https://raw.githubusercontent.com/google-deepmind/boxoban-levels/78011d8c86ad423bfb2e1005012393b4c3c24409/unfiltered/test/000.txt
PINNED=$(mktemp -d)/000.txt
i=0
until curl -sSfL -o "$PINNED" "$URL"; do
	i=$((i + 1))
	[ "$i" -lt 5 ] || { echo "m2: FAIL: cannot fetch the pinned file"; exit 1; }
	sleep 2
done
echo "m2: fetched the pinned 000.txt"

fail() { echo "m2: FAIL: $1"; exit 1; }

# Puzzle ; 0 is the first 10 rows after the header (lines 2-11).
sed -n '2,11p' "$PINNED" >$(dirname "$PINNED")/puzzle0.txt

# A blocked move (the player stands on a wall below) must print the level
# unchanged: level 1's rows equal puzzle 0's rows, then "not solved".
out=$("$BIN" --headless --level 1 --moves d) || fail "level 1 headless exited nonzero"
code=$?
[ "$code" -eq 0 ] || fail "level 1 headless exit $code"
rows=$(printf '%s\n' "$out" | head -n 10)
last=$(printf '%s\n' "$out" | tail -n 1)
[ "$last" = "not solved" ] || fail "last line is '$last', want 'not solved'"
if ! printf '%s\n' "$rows" | diff -q - "$(dirname "$PINNED")/puzzle0.txt" >/dev/null; then
	fail "level 1 rows differ from puzzle 0:
$rows"
fi
echo "m2: level 1 rows == puzzle 0, blocked move 'd' counted nothing, 'not solved'"

# A free move changes the board and still ends not solved, exit 0.
# (On level 1 the only free direction from the start is up, a push.)
out2=$("$BIN" --headless --level 1 --moves u)
[ "$(printf '%s\n' "$out2" | tail -n1)" = "not solved" ] || fail "move 'u' outcome wrong"
if printf '%s\n' "$out2" | head -n 10 | diff -q - "$(dirname "$PINNED")/puzzle0.txt" >/dev/null; then
	fail "move 'u' did not change the board"
fi
echo "m2: move 'u' changes the board, 'not solved', exit 0"

# A full solution ends with "solved", exit 0.
out3=$("$BIN" --headless --level 1 --moves 'UUUUdddrUUUURdrUlULLLdR')
[ "$(printf '%s\n' "$out3" | tail -n1)" = "solved" ] || fail "solution not solved"
echo "m2: solution of level 1 -> solved"

# A letter that is not a move: one line of error, exit 1, no panic.
out4=$("$BIN" --headless --level 1 --moves x 2>&1) && code=0 || code=$?
[ "$code" -eq 1 ] || fail "bad move letter exit $code, want 1"
case $out4 in *panic*) fail "bad move letter panicked" ;; esac
[ "$(printf '%s\n' "$out4" | grep -c .)" -eq 1 ] || fail "bad move letter: not one line: $out4"
echo "m2: bad letter 'x' -> exit 1, one line: $out4"
echo "m2: OK"