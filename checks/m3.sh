#!/bin/sh
# m3: headless plays and reports — --headless --level N --moves <letters>
# prints the level rows then solved/not solved, exit 0; a bad letter gives
# one error line and exit 1; the committed level-1 solution solves.
set -e
cd "$(dirname "$0")/.."
export PATH=/usr/local/go/bin:$PATH
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
go build -o "$tmp/qwenban" .

# A letter that is no move: one error line, exit 1.
out=$("$tmp/qwenban" --headless --level 1 --moves X 2>&1) && rc=0 || rc=$?
lines=$(printf '%s\n' "$out" | grep -c '' || true)
if [ $rc -ne 1 ] || [ "$lines" -ne 1 ]; then
	echo "m3 FAIL: --moves X: rc=$rc lines=$lines out=$out"
	exit 1
fi

# The committed level-1 solution: 10 board rows, last line solved, exit 0.
sol=$(head -1 testdata/solutions.txt)
out=$("$tmp/qwenban" --headless --level 1 --moves "$sol" 2>&1) && rc=0 || rc=$?
last=$(printf '%s\n' "$out" | tail -1)
boardlines=$(printf '%s\n' "$out" | grep -c '')
if [ $rc -ne 0 ] || [ "$last" != "solved" ] || [ "$boardlines" -ne 11 ]; then
	echo "m3 FAIL: solution run: rc=$rc last=$last lines=$boardlines"
	exit 1
fi
echo "m3 OK: bad letter -> one line exit 1; committed solution -> 10 rows + solved, exit 0"