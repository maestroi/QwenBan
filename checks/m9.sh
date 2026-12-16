#!/bin/sh
# M2: the solver works on tiny levels: qwenban solve t.xsb (the Wiki
# example) prints one line of l u r d, upper case for the push, exit 0;
# the cornered-box level u.xsb prints "no solution", exit 1.
set -e
cd "$(dirname "$0")/.."
go build -o qwenban .
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
printf '#####\n#@$.#\n#####\n' > "$tmp/t.xsb"
printf '####\n#$ #\n#@.#\n####\n' > "$tmp/u.xsb"
out=$(./qwenban solve "$tmp/t.xsb")
[ "$(printf '%s\n' "$out" | wc -l)" -eq 1 ] || { echo "m9: solve t.xsb not one line: $out"; exit 1; }
case "$out" in
R | r) ;;
*) echo "m9: solve t.xsb printed '$out', want the single push R"; exit 1 ;;
esac
if out=$(./qwenban solve "$tmp/u.xsb" 2>&1); then rc=0; else rc=$?; fi
[ "$rc" -eq 1 ] || { echo "m9: solve u.xsb exit $rc, want 1"; exit 1; }
[ "$out" = "no solution" ] || { echo "m9: solve u.xsb printed '$out', want 'no solution'"; exit 1; }
echo "m9: ok"