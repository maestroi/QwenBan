#!/bin/sh
# m5.sh — ACCEPTANCE.md M5: headless mode works.
# `--headless --level N --moves ...` prints the final board and, as the last
# line, `solved` or `not solved`, exit 0; a letter that is no move does
# nothing; a bad letter gives a one-line error, exit 1. Solutions of puzzles 0
# and 49 are the recorded BFS solutions used by the game's own test vectors.
set -e
here=$(cd "$(dirname "$0")/.." && pwd)
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
cd "$here"
go build -o "$tmp/qwenban" .
bin="$tmp/qwenban"
fails=0

expect_solved() { # level moves
	rc=0
	out=$("$bin" --headless --level "$1" --moves "$2") || rc=$?
	last=$(printf '%s\n' "$out" | tail -n 1)
	lines=$(printf '%s\n' "$out" | grep -c '' || true)
	if [ "$rc" -ne 0 ] || [ "$last" != "solved" ] || [ "$lines" -ne 11 ]; then
		echo "m5: FAIL level $1: exit $rc, $lines lines, last '$last', want exit 0, 11 lines, 'solved'"
		fails=$((fails + 1))
	fi
}

expect_blocked_unchanged() { # level moves
	"$bin" --headless --level "$1" --moves "" | head -10 > "$tmp/base.txt"
	rc=0
	out=$("$bin" --headless --level "$1" --moves "$2") || rc=$?
	last=$(printf '%s\n' "$out" | tail -n 1)
	printf '%s\n' "$out" | head -10 > "$tmp/board.txt"
	if [ "$rc" -ne 0 ] || [ "$last" != "not solved" ] || ! cmp -s "$tmp/base.txt" "$tmp/board.txt"; then
		echo "m5: FAIL level $1 moves '$2': exit $rc, last '$last', board changed"
		fails=$((fails + 1))
	fi
}

expect_error() { # args...
	rc=0
	out=$("$bin" "$@" 2>&1) || rc=$?
	lines=$(printf '%s\n' "$out" | grep -c '' || true)
	if [ "$rc" -ne 1 ] || [ "$lines" -ne 1 ]; then
		echo "m5: FAIL '$bin $*': exit $rc, $lines line(s), want exit 1 and one line"
		fails=$((fails + 1))
	fi
}

# Recorded solutions of puzzles 0 and 49 (levels 1 and 50), found by BFS.
expect_solved 1 "UUUUdddrUUUURdrUlULLLdR"
expect_solved 50 "uLdldlluRluuurDrR"
# A letter walking into a wall is no move: level 1 has a wall below the start.
expect_blocked_unchanged 1 "l"
expect_error --headless --level 1 --moves x
expect_error --headless --level 1 --moves u4

[ "$fails" -eq 0 ] || { echo "m5: FAIL $fails check(s) failed"; exit 1; }
echo "m5: OK — solutions end 'solved' exit 0 with the 10-row board; blocked move changes nothing; bad letter: one line, exit 1"