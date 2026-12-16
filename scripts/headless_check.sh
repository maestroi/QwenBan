#!/bin/sh
# headless_check.sh — GOAL.md's headless acceptance checks against a built
# binary. Usage: headless_check.sh [binary]   (default: ./qwenban)
set -e

bin=${1:-./qwenban}
fails=0

expect_solved() { # level moves
	code=0
	out=$("$bin" --headless --level "$1" --moves "$2") || code=$?
	last=$(printf '%s\n' "$out" | tail -n 1)
	if [ "$code" -ne 0 ] || [ "$last" != "solved" ]; then
		echo "headless_check: FAIL level $1: exit $code, last line '$last', want exit 0 and 'solved'"
		fails=$((fails + 1))
	fi
}

expect_not_solved() { # level moves
	code=0
	out=$("$bin" --headless --level "$1" --moves "$2") || code=$?
	last=$(printf '%s\n' "$out" | tail -n 1)
	if [ "$code" -ne 0 ] || [ "$last" != "not solved" ]; then
		echo "headless_check: FAIL level $1: exit $code, last line '$last', want exit 0 and 'not solved'"
		fails=$((fails + 1))
	fi
}

expect_error() { # args...
	code=0
	out=$("$bin" "$@" 2>&1) || code=$?
	lines=$(printf '%s\n' "$out" | grep -c '' || true)
	if [ "$code" -ne 1 ] || [ "$lines" -ne 1 ]; then
		echo "headless_check: FAIL '$bin $*': exit $code, $lines error lines, want exit 1 and one line"
		fails=$((fails + 1))
	fi
}

# Solutions of puzzles 0, 49 and 99 (levels 1, 50, 100), found by BFS.
expect_solved 1 "UUUUdddrUUUURdrUlULLLdR"
expect_solved 50 "uLdldlluRluuurDrR"
expect_solved 100 "rurrDrdLdDuuLUlDDlDldR"
# A blocked move does nothing: level 1 starts with a wall to the left.
expect_not_solved 1 "l"

expect_error --headless --level 1 --moves x
expect_error --level 101
expect_error --level 0
expect_error --bogus

if [ "$fails" -ne 0 ]; then
	echo "headless_check: $fails check(s) failed"
	exit 1
fi
echo "headless_check: OK"
