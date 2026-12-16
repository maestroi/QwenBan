#!/bin/sh
# m2: solve one level file (MVP) — the Sokoban Wiki example solves to one
# right push (R, lower-case r also correct), exit 0; a sealed level prints
# "no solution", exit 1.
set -e
cd "$(dirname "$0")/.."
export PATH=/usr/local/go/bin:$PATH
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
go build -o "$tmp/qwenban" .
printf '#####\n#@$.#\n#####\n' > "$tmp/one.xsb"
out=$("$tmp/qwenban" solve "$tmp/one.xsb" 2>&1) && rc=0 || rc=$?
lines=$(printf '%s\n' "$out" | grep -c '')
if [ $rc -ne 0 ] || [ "$lines" -ne 1 ] || { [ "$out" != "R" ] && [ "$out" != "r" ]; }; then
	echo "m2 FAIL: wiki example: rc=$rc lines=$lines out=$out"
	exit 1
fi
printf '#####\n#$@.#\n#####\n' > "$tmp/sealed.xsb"
out=$("$tmp/qwenban" solve "$tmp/sealed.xsb" 2>&1) && rc=0 || rc=$?
lines=$(printf '%s\n' "$out" | grep -c '')
if [ $rc -ne 1 ] || [ "$lines" -ne 1 ] || [ "$out" != "no solution" ]; then
	echo "m2 FAIL: sealed level: rc=$rc lines=$lines out=$out"
	exit 1
fi
echo "m2 OK: wiki example -> one right push, exit 0; sealed -> no solution, exit 1"