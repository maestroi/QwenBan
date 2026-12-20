#!/bin/sh
# M4: headless moves are case-insensitive (push marking worked out by the
# game), a blocked move does nothing, a bad letter is a one-line exit 1,
# and a solving sequence ends in "solved".
set -u
cd "$(dirname "$0")/.."
tmp=$(mktemp -d); trap 'rm -rf "$tmp"' EXIT INT TERM
go build -o "$tmp/qwenban" . || exit 1
"$tmp/qwenban" --headless --level 1 --moves l >"$tmp/lower" || exit 1
"$tmp/qwenban" --headless --level 1 --moves L >"$tmp/upper" || exit 1
cmp -s "$tmp/lower" "$tmp/upper" || { echo "m4: l and L differ"; exit 1; }
"$tmp/qwenban" --headless --level 1 --moves "" >"$tmp/empty" || exit 1
# Player starts on a wall to the south in level 1: d is blocked.
"$tmp/qwenban" --headless --level 1 --moves d >"$tmp/blocked" || exit 1
cmp -s "$tmp/empty" "$tmp/blocked" || { echo "m4: blocked move changed the board"; exit 1; }
"$tmp/qwenban" --headless --level 1 --moves x >"$tmp/out" 2>"$tmp/err" && code=0 || code=$?
[ "$code" = 1 ] || { echo "m4: invalid move exit $code, want 1"; exit 1; }
[ "$(wc -l < "$tmp/err")" = 1 ] || { echo "m4: invalid move not one line"; exit 1; }
"$tmp/qwenban" --headless --level 1 --moves UUUUdddrUUUURdrUlULLLdR >"$tmp/solved" || exit 1
[ "$(tail -1 "$tmp/solved")" = "solved" ] || { echo "m4: solving run did not solve"; exit 1; }
echo "m4: OK"
