#!/bin/sh
# M4 — headless playback: --headless --level N --moves prints the final board
# rows in the standard characters with "solved"/"not solved" as the last line,
# exit 0; a letter that is no move: one error line, exit 1; a blocked move
# does nothing, as in the game.
set -e
cd "$(dirname "$0")/../.."

go build -o qwenban .
trap 'rm -f qwenban' EXIT

# Level 1 solution (Boxoban puzzle 0): solved.
SOL="UUUUdddrUUUURdrUlULLLdR"

fail() { echo "FAIL: $1"; exit 1; }

# One push up from the start: the box at (8,6) goes to (7,6) — joining the box
# already at (7,7) — and the player takes (8,6).
rc=0
out=$(./qwenban --headless --level 1 --moves u 2>&1) || rc=$?
[ "$rc" -eq 0 ] || fail "exit $rc, want 0"
[ "$(printf '%s\n' "$out" | wc -l)" -eq 11 ] || fail "output has $(printf '%s\n' "$out" | wc -l) lines, want 11"
printf '%s\n' "$out" | grep -Fq '#####$$###' || { printf '%s\n' "$out"; fail "row 7 after the push"; }
printf '%s\n' "$out" | grep -Fq '#####@ ###' || { printf '%s\n' "$out"; fail "row 8 after the push"; }
printf '%s\n' "$out" | grep -Fq '##### ####' || { printf '%s\n' "$out"; fail "row 9 after the push"; }
[ "$(printf '%s\n' "$out" | tail -n 1)" = "not solved" ] || fail "last line is not 'not solved'"

# The level-1 solution solves it.
rc=0
out=$(./qwenban --headless --level 1 --moves "$SOL" 2>&1) || rc=$?
[ "$rc" -eq 0 ] || fail "solution exit $rc, want 0"
[ "$(printf '%s\n' "$out" | tail -n 1)" = "solved" ] || fail "last line is not 'solved'"

# A blocked move does nothing: down from the start is a wall.
rc=0
out=$(./qwenban --headless --level 1 --moves d 2>&1) || rc=$?
[ "$rc" -eq 0 ] || fail "blocked move exit $rc, want 0"
printf '%s\n' "$out" | grep -Fq '#####@####' || { printf '%s\n' "$out"; fail "player moved into a wall"; }
[ "$(printf '%s\n' "$out" | tail -n 1)" = "not solved" ] || fail "last line is not 'not solved'"

# With no moves the board is the level itself, row for row.
tmp=$(mktemp)
sed -n '2,11p' internal/levels/levels.txt > "$tmp"
./qwenban --headless --level 1 --moves "" | head -10 > "$tmp.out"
cmp -s "$tmp" "$tmp.out" || { diff "$tmp" "$tmp.out"; fail "board differs from puzzle 0"; }
rm -f "$tmp" "$tmp.out"

# A letter that is no move: one error line, exit 1, no panic.
rc=0
out=$(./qwenban --headless --level 1 --moves x 2>&1) || rc=$?
[ "$rc" -eq 1 ] || fail "bad letter exit $rc, want 1"
[ "$(printf '%s\n' "$out" | grep -c '[^ ]')" -eq 1 ] || fail "bad letter printed more than one line"
case "$out" in *panic*) fail "panic on bad letter" ;; esac

# Out-of-range level in headless mode: same contract.
rc=0
out=$(./qwenban --headless --level 101 --moves u 2>&1) || rc=$?
[ "$rc" -eq 1 ] || fail "level 101 exit $rc, want 1"

echo "m4: OK"