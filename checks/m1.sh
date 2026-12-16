#!/bin/sh
# m1: nothing regressed — the repo's own gate passes (./verify.sh ->
# "verify: OK") and the old headless mode still works: level 1 with the
# committed solution prints the board rows and ends "solved", exit 0.
set -e
cd "$(dirname "$0")/.."
export PATH=/usr/local/go/bin:$PATH
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
out=$(./verify.sh 2>&1) && rc=0 || rc=$?
if [ $rc -ne 0 ] || [ "$(printf '%s\n' "$out" | tail -1)" != "verify: OK" ]; then
	echo "m1 FAIL: verify.sh rc=$rc: $out"
	exit 1
fi
go build -o "$tmp/qwenban" .
sol=$(head -1 testdata/solutions.txt)
out=$("$tmp/qwenban" --headless --level 1 --moves "$sol" 2>&1) && rc=0 || rc=$?
last=$(printf '%s\n' "$out" | tail -1)
lines=$(printf '%s\n' "$out" | grep -c '')
if [ $rc -ne 0 ] || [ "$last" != "solved" ] || [ "$lines" -ne 11 ]; then
	echo "m1 FAIL: headless level 1: rc=$rc last=$last lines=$lines"
	exit 1
fi
# The old level list and the old flags still behave: --version, --level.
out=$("$tmp/qwenban" --version)
[ "$out" = "0.2.0" ] || {
	echo "m1 FAIL: --version printed $out"
	exit 1
}
echo "m1 OK: verify.sh OK; headless level 1 solved (10 rows + solved); --version works"